// Package app implements repodex CLI command execution.
package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/buildinfo"
	"github.com/memkit/repodex/internal/cachex"
	"github.com/memkit/repodex/internal/cli"
	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/gitx"
	"github.com/memkit/repodex/internal/hash"
	"github.com/memkit/repodex/internal/ignore"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/lang/factory"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/runtimecache"
	"github.com/memkit/repodex/internal/scan"
	"github.com/memkit/repodex/internal/statusx"
	"github.com/memkit/repodex/internal/store"
	"github.com/memkit/repodex/internal/textutil"
	"github.com/memkit/repodex/internal/tokenize"
	"github.com/memkit/repodex/internal/treesitter"
)

// StatusResponse describes output of status command.
type StatusResponse struct {
	Indexed       bool  `json:"indexed"`
	IndexedAtUnix int64 `json:"indexed_at_unix"`
	FileCount     int   `json:"file_count"`
	ChunkCount    int   `json:"chunk_count"`
	TermCount     int   `json:"term_count"`
	Dirty         bool  `json:"dirty"`
	ChangedFiles  int   `json:"changed_files"`

	// Git status diagnostics (useful for reminding to commit the index). Kept for backward compatibility.
	GitDirtyPathCount   int  `json:"git_dirty_path_count,omitempty"`
	GitDirtyRepodexOnly bool `json:"git_dirty_repodex_only,omitempty"`

	GitBaseHead         string   `json:"git_base_head,omitempty"`
	GitCurrentHead      string   `json:"git_current_head,omitempty"`
	GitWorktreeClean    bool     `json:"git_worktree_clean,omitempty"`
	GitChangedPathCount int      `json:"git_changed_path_count,omitempty"`
	GitChangedPaths     []string `json:"git_changed_paths,omitempty"`
	// GitChangedReason is a git-domain signal (not a SyncPlan why).
	GitChangedReason    string            `json:"git_changed_reason,omitempty"`
	GitChangedIndexable bool              `json:"git_changed_indexable,omitempty"`
	SyncPlan            *statusx.SyncPlan `json:"sync_plan,omitempty"`
}

// Run executes the CLI app and returns an exit code.
func Run(args []string) int {
	_, _ = runtimecache.EnsureTiktokenEnv()
	args, reread := stripRereadFlag(args)

	if req, handled, err := parseImplicitFetchArgs(args); handled {
		if err != nil {
			printRulesHintError(err)
			return 1
		}
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), !req.JSONOut, func() error {
			return runFetchRange(repoRoot, req)
		}); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if len(args) == 0 {
		if err := runVersion(); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if req, handled, err := parseReadPathArgs(args); handled {
		if err != nil {
			printRulesHintError(err)
			return 1
		}
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), true, func() error {
			return runReadPathMode(repoRoot, req)
		}); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}

	cmd, err := cli.Parse(args)
	if err != nil {
		printRulesHintError(err)
		return 1
	}

	switch cmd.Action {
	case "version":
		if err := runVersion(); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "init":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runInit(repoRoot, cmd.Force); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "status":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runStatusCheck(repoRoot); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "rules":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), shouldGuardAction("rules"), func() error {
			return runRules(repoRoot)
		}); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "sync":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runIndexSync(repoRoot); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		printSyncSummary(repoRoot)
		return 0
	case "update":
		if err := runUpdate(); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "search":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), shouldGuardAction("search"), func() error {
			return runSearch(repoRoot, cmd.Q, cmd.WordsOnly, cmd.GrepOnly, cmd.MatchCase, cmd.ExtFilter, cmd.ExtFilterProvided, cmd.Page, cmd.QPaths, cmd.QSections)
		}); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "files":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), shouldGuardAction("files"), func() error {
			return runFiles(repoRoot, cmd.FilesGlob, cmd.FilesExt, cmd.FilesExtProvided, cmd.FilesTree, cmd.FilesLines)
		}); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "tokens":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runTokens(repoRoot, cmd.Path, cmd.Timing); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "list":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), shouldGuardAction("list"), func() error {
			return runList(cmd.Path)
		}); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "hash":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runHash(repoRoot, cmd.Path); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "etag":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		start, end, ok, err := parseLineRange(cmd.Range)
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if !ok {
			_, _ = fmt.Fprintln(os.Stderr, "invalid line range")
			return 1
		}
		if err := runETag(repoRoot, cmd.Path, start, end); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "symbol":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), shouldGuardAction("symbol"), func() error {
			return runSymbol(repoRoot, cmd.SymbolPath, cmd.SymbolLine)
		}); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "map":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		format, err := resolveStructureFormat(repoRoot, cmd.StructureFormat)
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := requireScopedMapPath(cmd.MapMode, cmd.MapPath); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		switch cmd.MapMode {
		case "":
			if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), shouldGuardAction("map"), func() error {
				return runMap(repoRoot, format, cmd.MapPath)
			}); err != nil {
				_, _ = fmt.Fprintln(os.Stderr, err)
				return 1
			}
			return 0
		case "snapshot":
			if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), shouldGuardAction("map"), func() error {
				return runMapSnapshot(repoRoot, format, cmd.MapPath)
			}); err != nil {
				_, _ = fmt.Fprintln(os.Stderr, err)
				return 1
			}
			return 0
		case "snapshot_sync":
			if err := runWithReadGuard(repoRoot, args, reread, readGuardTimeoutForRoot(repoRoot), shouldGuardAction("map"), func() error {
				return runMapSnapshotSync(repoRoot, format, cmd.MapPath, cmd.MapDiffFull)
			}); err != nil {
				_, _ = fmt.Fprintln(os.Stderr, err)
				return 1
			}
			return 0
		default:
			_, _ = fmt.Fprintln(os.Stderr, "unknown map mode")
			return 1
		}
	case "index":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		switch cmd.Subcommand {
		case "sync":
			if err := runIndexSync(repoRoot); err != nil {
				_, _ = fmt.Fprintln(os.Stderr, err)
				return 1
			}
			printSyncSummary(repoRoot)
			return 0
		case "status":
			if err := runStatus(repoRoot, cmd.JSON); err != nil {
				_, _ = fmt.Fprintln(os.Stderr, err)
				return 1
			}
			return 0
		}
	case "popularity":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runPopularity(repoRoot, cmd.Subcommand, cmd.Page); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "hot":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runHot(repoRoot, cmd.Subcommand, cmd.Page); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	return 1
}

func resolveStructureFormat(root string, override string) (string, error) {
	if strings.TrimSpace(override) != "" {
		return override, nil
	}
	userCfg, _, err := config.LoadUserConfig(store.ConfigPath(root))
	if err != nil {
		if os.IsNotExist(err) {
			return config.DefaultRuntimeConfig().StructureFormat, nil
		}
		return "", err
	}
	cfg, _, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
	if err != nil {
		return "", err
	}
	return cfg.StructureFormat, nil
}

func requireScopedMapPath(mapMode string, mapPath string) error {
	if normalizeMapPath(mapPath) == "" {
		switch mapMode {
		case "snapshot":
			return fmt.Errorf("map scope required: use repodex map snapshot <scope_path>")
		case "snapshot_sync":
			return fmt.Errorf("map scope required: use repodex map snapshot sync <scope_path>")
		default:
			return fmt.Errorf("map scope required: use repodex map <scope_path>")
		}
	}
	return nil
}

func printRulesHintError(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	_, _ = fmt.Fprintln(os.Stderr, "wrong cmd usage. run `repodex rules` if you forgot the rules.")
}

func runInit(root string, force bool) error {
	dir := store.Dir(root)
	cfgPath := store.ConfigPath(root)
	ignorePath := store.IgnorePath(root)
	if !force {
		if exists, err := fileExistsOk(dir); err != nil {
			return err
		} else if exists {
			return fmt.Errorf("%s already exists; rerun with --force to overwrite", dir)
		}
		if exists, err := fileExistsOk(cfgPath); err != nil {
			return err
		} else if exists {
			return fmt.Errorf("%s already exists; rerun with --force to overwrite", cfgPath)
		}
		if exists, err := fileExistsOk(ignorePath); err != nil {
			return err
		} else if exists {
			return fmt.Errorf("%s already exists; rerun with --force to overwrite", ignorePath)
		}
	}
	if force {
		if err := os.RemoveAll(dir); err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := os.Remove(cfgPath); err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := os.Remove(ignorePath); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := ensureGitignoreRepodex(root); err != nil {
		return err
	}

	defaults := config.DefaultRuntimeConfig()
	detected, err := profile.DetectProfiles(profile.DetectContext{Root: root})
	if err != nil {
		return err
	}
	profiles, err := selectInitProfiles(detected)
	if err != nil {
		return err
	}

	userCfg := config.UserConfig{Profiles: profiles}
	if err := config.SaveUserConfig(cfgPath, userCfg); err != nil {
		return err
	}

	resolved, err := profile.ResolveProfiles(profiles)
	if err != nil {
		return err
	}
	ignorePatterns := append([]string{}, profile.GlobalScanIgnore()...)
	for _, p := range resolved {
		if rules := p.Rules(); len(rules.ScanIgnore) > 0 {
			ignorePatterns = append(ignorePatterns, rules.ScanIgnore...)
		}
	}
	if err := ignore.WriteIgnore(ignorePath, ignorePatterns); err != nil {
		return err
	}

	repoHead := currentRepoHead(root)
	cfg, profiles, err := config.ApplyOverrides(defaults, userCfg)
	if err != nil {
		return err
	}
	rules, err := profile.BuildEffectiveRules(root, profiles, cfg)
	if err != nil {
		return err
	}
	cfgHash, err := combinedConfigHash(cfg, rules.RulesHash)
	if err != nil {
		return err
	}
	meta := store.NewMeta(config.IndexVersion, 0, 0, 0, cfgHash, repoHead)
	meta.Cache = &store.CacheMeta{
		CacheVersion:  cachex.CacheVersion,
		SchemaVersion: store.SchemaVersion,
		ConfigHash:    cfgHash,
		Profiles:      append([]string(nil), profiles...),
	}
	if err := store.SaveMeta(store.MetaPath(root), meta); err != nil {
		return err
	}
	return runIndexSync(root)
}

func ensureGitignoreRepodex(root string) error {
	path := filepath.Join(root, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return os.WriteFile(path, []byte(".repodex\n"), 0o644)
		}
		return err
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 {
		lines[0] = strings.TrimPrefix(lines[0], "\ufeff")
	}
	for _, line := range lines {
		if strings.TrimSpace(line) == ".repodex" {
			return nil
		}
	}
	needsNewline := len(data) > 0 && data[len(data)-1] != '\n'
	content := string(data)
	if needsNewline {
		content += "\n"
	}
	content += ".repodex\n"
	return os.WriteFile(path, []byte(content), 0o644)
}

func precomputedFromCache(entry cachex.CacheEntry) (index.PrecomputedFile, error) {
	if len(entry.Chunks) != len(entry.Tokens) {
		return index.PrecomputedFile{}, fmt.Errorf("cache invalid for %s: chunk/token length mismatch", entry.RelPath)
	}
	const maxU32 = uint64(^uint32(0))
	chunks := make([]index.PrecomputedChunk, 0, len(entry.Chunks))
	for idx, ch := range entry.Chunks {
		if ch.Start < 1 || ch.End < 1 || ch.End < ch.Start {
			return index.PrecomputedFile{}, fmt.Errorf("cache invalid for %s: invalid chunk line range", entry.RelPath)
		}
		if uint64(ch.Start) > maxU32 || uint64(ch.End) > maxU32 {
			return index.PrecomputedFile{}, fmt.Errorf("cache invalid for %s: invalid chunk line range", entry.RelPath)
		}
		chunks = append(chunks, index.PrecomputedChunk{
			StartLine: uint32(ch.Start),
			EndLine:   uint32(ch.End),
			Snippet:   ch.Snippet,
			Tokens:    entry.Tokens[idx],
		})
	}
	return index.PrecomputedFile{
		Path:   filepath.ToSlash(entry.RelPath),
		MTime:  entry.MTime,
		Size:   entry.Size,
		Hash64: entry.Hash64,
		Chunks: chunks,
	}, nil
}

func buildCacheEntry(ref scan.FileRef, plugins []lang.LanguagePlugin, extMap map[string]lang.LanguagePlugin, cfg config.Config, tokenCfg config.TokenizationConfig) (index.PrecomputedFile, cachex.CacheEntry, error) {
	plugin, ok := lang.SelectPlugin(plugins, extMap, ref.RelPath)
	if !ok {
		return index.PrecomputedFile{}, cachex.CacheEntry{}, fmt.Errorf("no plugin matches %s", ref.RelPath)
	}
	content, err := os.ReadFile(ref.AbsPath)
	if err != nil {
		return index.PrecomputedFile{}, cachex.CacheEntry{}, err
	}
	normalized := textutil.NormalizeNewlinesBytes(content)
	hash64 := hash.Sum64(normalized)

	chunkDrafts, err := plugin.ChunkFile(ref.RelPath, normalized, cfg.Chunk, cfg.Limits)
	if err != nil {
		return index.PrecomputedFile{}, cachex.CacheEntry{}, err
	}
	lines := strings.Split(string(normalized), "\n")
	tokenizer := tokenize.New(tokenCfg)
	pathTokens := tokenizer.Path(ref.RelPath)

	lineTokens := make([][]string, len(lines))
	if tokenCfg.TokenizeStringLiterals {
		for i, line := range lines {
			lineTokens[i] = tokenizer.Text(line)
		}
	} else {
		var st tokenize.StringScanState
		for i, line := range lines {
			lineTokens[i] = tokenizer.TextWithState(line, &st)
		}
	}

	precomputedChunks := make([]index.PrecomputedChunk, 0, len(chunkDrafts))
	cacheChunks := make([]cachex.LocalChunk, 0, len(chunkDrafts))
	tokenSets := make([][]string, 0, len(chunkDrafts))

	for _, ch := range chunkDrafts {
		start := int(ch.StartLine)
		end := int(ch.EndLine)
		if start < 1 {
			start = 1
		}
		if end > len(lines) {
			end = len(lines)
		}
		tokenSet := make(map[string]struct{}, len(pathTokens))
		for _, tok := range pathTokens {
			tokenSet[tok] = struct{}{}
		}
		for idx := start - 1; idx < end && idx >= 0 && idx < len(lineTokens); idx++ {
			for _, tok := range lineTokens[idx] {
				tokenSet[tok] = struct{}{}
			}
		}
		// Invariant: tokens are unique and sorted to keep downstream index building deterministic.
		tokens := make([]string, 0, len(tokenSet))
		for tok := range tokenSet {
			tokens = append(tokens, tok)
		}
		sort.Strings(tokens)
		precomputedChunks = append(precomputedChunks, index.PrecomputedChunk{
			StartLine: ch.StartLine,
			EndLine:   ch.EndLine,
			Snippet:   ch.Snippet,
			Tokens:    tokens,
		})
		cacheChunks = append(cacheChunks, cachex.LocalChunk{
			Start:   int(ch.StartLine),
			End:     int(ch.EndLine),
			Snippet: ch.Snippet,
		})
		tokenSets = append(tokenSets, tokens)
	}

	file := index.PrecomputedFile{
		Path:   filepath.ToSlash(ref.RelPath),
		MTime:  ref.MTime,
		Size:   ref.Size,
		Hash64: hash64,
		Chunks: precomputedChunks,
	}
	cacheEntry := cachex.CacheEntry{
		RelPath: filepath.ToSlash(ref.RelPath),
		Size:    ref.Size,
		MTime:   ref.MTime,
		Hash64:  hash64,
		Chunks:  cacheChunks,
		Tokens:  tokenSets,
	}
	return file, cacheEntry, nil
}

// autoBootstrap writes a minimal zero-config setup (.repodex.json with
// auto-detected profiles + .repodex.ignore) so first-run commands work on a
// fresh clone. It never prompts and never touches tracked files (including
// .gitignore) — that remains explicit `repodex init` behavior.
func autoBootstrap(root string) error {
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		return err
	}
	detected, err := profile.DetectProfiles(profile.DetectContext{Root: root})
	if err != nil {
		return err
	}
	profiles, err := profilesFromDetected(detected)
	if err != nil {
		return err
	}
	userCfg := config.UserConfig{Profiles: profiles}
	cfgPath := store.ConfigPath(root)
	if _, statErr := os.Stat(cfgPath); os.IsNotExist(statErr) {
		if err := config.SaveUserConfig(cfgPath, userCfg); err != nil {
			return err
		}
	} else if statErr != nil {
		return fmt.Errorf("cannot inspect existing config %s: %v", cfgPath, statErr)
	}
	resolved, err := profile.ResolveProfiles(profiles)
	if err != nil {
		return err
	}
	ignorePatterns := append([]string{}, profile.GlobalScanIgnore()...)
	for _, p := range resolved {
		if rules := p.Rules(); len(rules.ScanIgnore) > 0 {
			ignorePatterns = append(ignorePatterns, rules.ScanIgnore...)
		}
	}
	ignPath := store.IgnorePath(root)
	ignoreNote := ""
	if _, statErr := os.Stat(ignPath); os.IsNotExist(statErr) {
		if err := ignore.WriteIgnore(ignPath, ignorePatterns); err != nil {
			return err
		}
	} else {
		// Never overwrite an existing ignore file — it may be tracked user content.
		ignoreNote = " (existing .repodex.ignore preserved)"
	}
	_, _ = fmt.Fprintf(os.Stdout, "auto-created .repodex.json profiles%v%s (zero-config bootstrap; run `repodex init --force` to reconfigure)\n", profiles, ignoreNote)
	return nil
}

// printSyncSummary prints a one-line index summary after an explicit sync so
// agents can verify indexing happened without a second command.
func printSyncSummary(root string) {
	meta, err := store.LoadMeta(store.MetaPath(root))
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(os.Stdout, "indexed files%d chunks%d terms%d\n", meta.FileCount, meta.ChunkCount, meta.TermCount)
}

// snapshotStalePaths compares every indexed file's current normalized content
// hash against the hash stored in files.dat and returns the paths that diverged
// (edited-and-restored, externally modified, or unreadable). This is the
// content-identity check git status cannot provide.
func snapshotStalePaths(root string) ([]string, error) {
	entries, err := index.LoadFileEntries(store.FilesPath(root))
	if err != nil {
		// A corrupt or unreadable file table is not "up to date": the caller
		// must rebuild the full generation rather than silently accept the noop.
		return nil, err
	}
	var stale []string
	for _, e := range entries {
		full := filepath.Join(root, filepath.FromSlash(e.Path))
		content, err := os.ReadFile(full)
		if err != nil {
			stale = append(stale, e.Path)
			continue
		}
		if hash.Sum64(textutil.NormalizeNewlinesBytes(content)) != e.Hash64 {
			stale = append(stale, e.Path)
		}
	}
	return stale, nil
}

func runIndexSync(root string) error {
	if _, err := os.Stat(store.ConfigPath(root)); err != nil {
		if bootErr := autoBootstrap(root); bootErr != nil {
			return fmt.Errorf("repodex is not configured for this repo: %v", bootErr)
		}
	}
	st, err := computeStatusResolved(root)
	if err != nil {
		return err
	}
	var stalePaths []string
	if st.SyncPlan != nil && st.SyncPlan.Mode == statusx.ModeNoop {
		// Git state alone cannot prove the indexed snapshot matches worktree
		// content: edit → sync → restore leaves git clean while the index still
		// holds the edited generation. Validate per-file content identity before
		// accepting the noop.
		var snapErr error
		stalePaths, snapErr = snapshotStalePaths(root)
		if snapErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "index file table unreadable (%v); rebuilding full generation\n", snapErr)
			stalePaths = nil
		} else if len(stalePaths) == 0 {
			return nil
		}
	}

	cfgPath := store.ConfigPath(root)
	userCfg, _, err := config.LoadUserConfig(cfgPath)
	if err != nil {
		return err
	}
	cfg, profiles, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
	if err != nil {
		return err
	}
	rules, err := profile.BuildEffectiveRules(root, profiles, cfg)
	if err != nil {
		return err
	}
	cfgHash, err := combinedConfigHash(cfg, rules.RulesHash)
	if err != nil {
		return err
	}

	plugins := factory.PluginsForProfiles(profiles)
	if len(plugins) == 0 {
		return fmt.Errorf("no language plugins available for profiles: %v", profiles)
	}
	extMap := factory.ExtensionMapForProfiles(profiles)

	changedSet := make(map[string]struct{})
	fullRebuild := true
	if st.SyncPlan != nil {
		for _, p := range st.SyncPlan.ChangedPaths {
			changedSet[filepath.ToSlash(p)] = struct{}{}
		}
		for _, p := range stalePaths {
			changedSet[filepath.ToSlash(p)] = struct{}{}
		}
		fullRebuild = st.SyncPlan.Why == statusx.WhyMissingIndex ||
			st.SyncPlan.Why == statusx.WhySchemaChanged ||
			st.SyncPlan.Why == statusx.WhyConfigChanged
	}

	if fullRebuild {
		if err := cachex.Purge(root); err != nil && !os.IsNotExist(err) {
			return err
		}
	}

	purged, err := cachex.EnsureMeta(root, cachex.Meta{
		ConfigHash: cfgHash,
		Profiles:   append([]string(nil), profiles...),
	})
	if err != nil {
		return err
	}
	if purged {
		fullRebuild = true
	}

	refs, err := scan.WalkRefs(root, rules)
	if err != nil {
		return err
	}

	precomputed := make([]index.PrecomputedFile, 0, len(refs))
	for _, ref := range refs {
		rebuild := fullRebuild
		if !rebuild {
			_, rebuild = changedSet[ref.RelPath]
		}
		if !rebuild {
			entry, ok, err := cachex.LoadByPath(root, ref.RelPath)
			if err != nil {
				return err
			}
			if ok {
				// Validate content identity before reusing: git status can report
				// clean while the indexed snapshot is dirty (edit → sync → restore),
				// so a cache hit must prove the current bytes match the cached hash.
				reuse := false
				if content, readErr := os.ReadFile(ref.AbsPath); readErr == nil {
					reuse = hash.Sum64(textutil.NormalizeNewlinesBytes(content)) == entry.Hash64
				}
				if reuse {
					file, err := precomputedFromCache(entry)
					if err != nil {
						return err
					}
					precomputed = append(precomputed, file)
					continue
				}
			}
		}

		file, cacheEntry, err := buildCacheEntry(ref, plugins, extMap, cfg, rules.TokenConfig)
		if err != nil {
			return err
		}
		if err := cachex.Save(root, cacheEntry); err != nil {
			return err
		}
		precomputed = append(precomputed, file)
	}

	fileEntries, chunkEntries, postings, err := index.BuildFromPrecomputed(precomputed)
	if err != nil {
		return err
	}

	if err := index.Serialize(root, fileEntries, chunkEntries, postings); err != nil {
		return err
	}

	repoHead := currentRepoHead(root)
	meta := store.NewMeta(config.IndexVersion, len(fileEntries), len(chunkEntries), len(postings), cfgHash, repoHead)
	meta.Cache = &store.CacheMeta{
		CacheVersion:  cachex.CacheVersion,
		SchemaVersion: store.SchemaVersion,
		ConfigHash:    cfgHash,
		Profiles:      append([]string(nil), profiles...),
	}
	if err := store.SaveMeta(store.MetaPath(root), meta); err != nil {
		return err
	}
	return nil
}

func runStatus(root string, jsonOut bool) error {
	resp, err := computeStatusResolved(root)
	if err != nil {
		return err
	}
	return outputStatus(resp, jsonOut)
}

func outputStatus(resp StatusResponse, jsonOut bool) error {
	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		return enc.Encode(resp)
	}
	if _, err := fmt.Printf("Indexed: %v\nDirty: %v\nChanged files: %d\n",
		resp.Indexed, resp.Dirty, resp.ChangedFiles); err != nil {
		return err
	}
	if !resp.GitWorktreeClean && resp.GitDirtyRepodexOnly {
		if _, err := fmt.Printf("Git: working tree dirty due to .repodex only (commit index artifacts if you rely on portable index)\n"); err != nil {
			return err
		}
	} else if !resp.GitWorktreeClean {
		if _, err := fmt.Printf("Git: working tree dirty (%d paths)\n", resp.GitDirtyPathCount); err != nil {
			return err
		}
	}
	if resp.SyncPlan != nil {
		if _, err := fmt.Printf("Sync plan: mode=%s, why=%s\n", resp.SyncPlan.Mode, resp.SyncPlan.Why); err != nil {
			return err
		}
		if resp.SyncPlan.Why == statusx.WhyGitChangedNonIndexable && resp.GitDirtyRepodexOnly {
			if _, err := fmt.Printf("Note: repo dirty only due to .repodex; commit index artifacts for portability.\n"); err != nil {
				return err
			}
		}
	}
	return nil
}

func fileExistsOk(path string) (bool, error) {
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func computeStatus(start string) (StatusResponse, error) {
	root, err := resolveRepoRoot(start)
	if err != nil {
		return StatusResponse{}, err
	}
	return computeStatusResolved(root)
}

func computeStatusResolved(root string) (StatusResponse, error) {
	metaPath := store.MetaPath(root)
	filesPath := store.FilesPath(root)
	chunksPath := store.ChunksPath(root)
	termsPath := store.TermsPath(root)
	postingsPath := store.PostingsPath(root)
	cfgPath := store.ConfigPath(root)

	metaExists, err := fileExistsOk(metaPath)
	if err != nil {
		return StatusResponse{}, err
	}
	filesExists, err := fileExistsOk(filesPath)
	if err != nil {
		return StatusResponse{}, err
	}
	chunksExists, err := fileExistsOk(chunksPath)
	if err != nil {
		return StatusResponse{}, err
	}
	termsExists, err := fileExistsOk(termsPath)
	if err != nil {
		return StatusResponse{}, err
	}
	postingsExists, err := fileExistsOk(postingsPath)
	if err != nil {
		return StatusResponse{}, err
	}

	if !metaExists || !filesExists || !chunksExists || !termsExists || !postingsExists {
		var meta store.Meta
		if metaExists {
			if loaded, err := store.LoadMeta(metaPath); err == nil {
				meta = loaded
			}
		}
		userCfg, _, err := config.LoadUserConfig(cfgPath)
		if err != nil {
			return StatusResponse{}, err
		}
		cfg, profiles, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
		if err != nil {
			return StatusResponse{}, err
		}
		rules, err := profile.BuildEffectiveRules(root, profiles, cfg)
		if err != nil {
			return StatusResponse{}, err
		}

		gitInfo := statusx.CollectGitInfo(root, meta.RepoHead, rules.IncludeExt)
		if !gitInfo.Repo {
			return StatusResponse{}, fmt.Errorf("repodex requires a git repository")
		}
		resp := StatusResponse{
			Indexed:       false,
			IndexedAtUnix: 0,
			FileCount:     0,
			ChunkCount:    0,
			TermCount:     0,
			Dirty:         true,
			ChangedFiles:  0,
		}
		applyGitInfo(&resp, gitInfo)
		resp.SyncPlan = &statusx.SyncPlan{
			Mode:             statusx.ModeFull,
			Why:              statusx.WhyMissingIndex,
			BaseHead:         gitInfo.BaseHead,
			CurrentHead:      gitInfo.CurrentHead,
			WorktreeClean:    gitInfo.WorktreeClean,
			ChangedPaths:     gitInfo.ChangedPaths,
			ChangedPathCount: gitInfo.ChangedPathCount,
		}
		resp.Dirty = resp.SyncPlan.Mode != statusx.ModeNoop
		if gitInfo.Repo {
			resp.ChangedFiles = resp.SyncPlan.ChangedPathCount
		}
		return resp, nil
	}

	meta, err := store.LoadMeta(metaPath)
	if err != nil {
		return StatusResponse{}, err
	}

	userCfg, _, err := config.LoadUserConfig(cfgPath)
	if err != nil {
		return StatusResponse{}, err
	}
	cfg, profiles, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
	if err != nil {
		return StatusResponse{}, err
	}
	rules, err := profile.BuildEffectiveRules(root, profiles, cfg)
	if err != nil {
		return StatusResponse{}, err
	}
	cfgHash, err := combinedConfigHash(cfg, rules.RulesHash)
	if err != nil {
		return StatusResponse{}, err
	}

	gitInfo := statusx.CollectGitInfo(root, meta.RepoHead, rules.IncludeExt)
	if !gitInfo.Repo {
		return StatusResponse{}, fmt.Errorf("repodex requires a git repository")
	}

	plan := statusx.BuildSyncPlan(meta, cfgHash, gitInfo)

	resp := StatusResponse{
		Indexed:       true,
		IndexedAtUnix: meta.IndexedAtUnix,
		FileCount:     meta.FileCount,
		ChunkCount:    meta.ChunkCount,
		TermCount:     meta.TermCount,
		Dirty:         plan.Mode != statusx.ModeNoop,
		ChangedFiles:  plan.ChangedPathCount,
	}
	applyGitInfo(&resp, gitInfo)
	resp.SyncPlan = plan
	return resp, nil
}

func applyGitInfo(resp *StatusResponse, info statusx.GitInfo) {
	resp.GitDirtyPathCount = info.DirtyPathCount
	resp.GitDirtyRepodexOnly = info.DirtyRepodexOnly
	resp.GitBaseHead = info.BaseHead
	resp.GitCurrentHead = info.CurrentHead
	resp.GitWorktreeClean = info.WorktreeClean
	resp.GitChangedPathCount = info.ChangedPathCount
	resp.GitChangedPaths = info.ChangedPaths
	if len(resp.GitChangedPaths) > 200 {
		resp.GitChangedPaths = resp.GitChangedPaths[:200] // display-only truncation; SyncPlan keeps the full set
	}
	resp.GitChangedReason = info.ChangedReason
	resp.GitChangedIndexable = info.Repo && info.ChangedPathCount > 0
	// For non-git repos, keep git_* fields empty; SyncPlan explains not_git_repo.
	if !info.Repo {
		resp.GitChangedReason = ""
		resp.GitChangedPaths = nil
		resp.GitChangedPathCount = 0
		resp.GitChangedIndexable = false
	}
}

func combinedConfigHash(cfg config.Config, rulesHash uint64) (uint64, error) {
	state := struct {
		Chunk     config.ChunkingConfig
		Scan      config.ScanConfig
		Limits    config.LimitsConfig
		RulesHash uint64
	}{
		Chunk:     cfg.Chunk,
		Scan:      cfg.Scan,
		Limits:    cfg.Limits,
		RulesHash: rulesHash,
	}
	bytes, err := json.Marshal(state)
	if err != nil {
		return 0, err
	}
	return hash.Sum64(bytes), nil
}

func runVersion() error {
	info := buildinfo.Read()
	version := info.Version
	if version == "" {
		version = "unknown"
	}
	buildTime := info.BuildTime
	if buildTime == "" {
		buildTime = info.VcsTime
	}
	if buildTime == "" {
		buildTime = "unknown"
	}
	commit := info.Commit
	if commit == "" {
		commit = "unknown"
	}
	sourceRoot := info.SourceRoot
	if sourceRoot == "" {
		sourceRoot = "unknown"
	}
	if _, err := fmt.Printf("Version: %s\nBuild time: %s\nCommit: %s\nSource root: %s\n", version, buildTime, commit, sourceRoot); err != nil {
		return err
	}
	return nil
}

func currentRepoHead(root string) string {
	isRepo, err := gitx.IsRepo(root)
	if err != nil || !isRepo {
		return ""
	}
	head, err := gitx.Head(root)
	if err != nil {
		return ""
	}
	return head
}

func resolveRepoRoot(start string) (string, error) {
	root, err := gitx.TopLevel(start)
	if err != nil {
		return "", fmt.Errorf("repodex requires a git repository")
	}
	treesitter.SetCacheDir(root)
	return root, nil
}
