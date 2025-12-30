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
	"github.com/memkit/repodex/internal/fetch"
	"github.com/memkit/repodex/internal/format"
	"github.com/memkit/repodex/internal/gitx"
	"github.com/memkit/repodex/internal/hash"
	"github.com/memkit/repodex/internal/ignore"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/lang/factory"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/scan"
	"github.com/memkit/repodex/internal/search"
	"github.com/memkit/repodex/internal/serve"
	"github.com/memkit/repodex/internal/statusx"
	"github.com/memkit/repodex/internal/store"
	"github.com/memkit/repodex/internal/textutil"
	"github.com/memkit/repodex/internal/tokenize"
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
	if req, handled, err := parseImplicitFetchArgs(args); handled {
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runFetchRange(repoRoot, req); err != nil {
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
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runReadPathMode(repoRoot, req); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}

	cmd, err := cli.Parse(args)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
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
		if err := runStatus(repoRoot, cmd.JSON); err != nil {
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
		return 0
	case "search":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		scope := !cmd.NoScope
		if err := runSearch(repoRoot, cmd.Q, cmd.TopK, cmd.Page, cmd.QMode, cmd.QBackend, cmd.JSON, cmd.Score, cmd.NoFormat, cmd.Explain, scope, cmd.Color, cmd.FilterKind, cmd.WordsOnly, cmd.MatchCase, cmd.ExtFilter, cmd.ExtFilterProvided); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "fetch":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runFetch(repoRoot, cmd.IDs, cmd.MaxLines); err != nil {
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
		if err := runFiles(repoRoot, cmd.FilesGlob, cmd.FilesExt, cmd.FilesExtProvided, cmd.FilesLimit); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "list":
		if err := runList(cmd.Path); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case "structure":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := runStructure(repoRoot, cmd.Path); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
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
			return 0
		case "status":
			if err := runStatus(repoRoot, cmd.JSON); err != nil {
				_, _ = fmt.Fprintln(os.Stderr, err)
				return 1
			}
			return 0
		}
	case "serve":
		repoRoot, err := resolveRepoRoot(".")
		if err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if cmd.Stdio {
			if err := runServeStdio(repoRoot); err != nil {
				_, _ = fmt.Fprintln(os.Stderr, err)
				return 1
			}
			return 0
		}
		_, _ = fmt.Fprintln(os.Stderr, "serve supports --stdio only")
		return 1
	}
	return 1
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

	defaults := config.DefaultRuntimeConfig()
	profiles := []string{"ts_js"}
	detected, err := profile.DetectProfiles(profile.DetectContext{Root: root})
	if err != nil {
		return err
	}
	if len(detected.Profiles) > 0 {
		profiles = make([]string, 0, len(detected.Profiles))
		for _, p := range detected.Profiles {
			profiles = append(profiles, p.ID())
		}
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
	return nil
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

func runIndexSync(root string) error {
	st, err := computeStatusResolved(root)
	if err != nil {
		return err
	}
	if st.SyncPlan != nil && st.SyncPlan.Mode == statusx.ModeNoop {
		return nil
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
				file, err := precomputedFromCache(entry)
				if err != nil {
					return err
				}
				precomputed = append(precomputed, file)
				continue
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

func runServeStdio(root string) error {
	statusFn := func() (interface{}, error) {
		return computeStatusResolved(root)
	}
	syncFn := func() (interface{}, error) {
		if err := runIndexSync(root); err != nil {
			return nil, err
		}
		return computeStatusResolved(root)
	}
	return serve.ServeStdio(root, statusFn, syncFn)
}

func runSearch(root string, q string, topK int, page int, qMode bool, qBackend string, jsonOut bool, showScore bool, noFormat bool, explain bool, scope bool, color string, filterKind string, wordsOnly bool, matchCase bool, extFilter string, extFilterProvided bool) error {
	if q == "" {
		return fmt.Errorf("query cannot be empty")
	}
	if qMode {
		topK = 5
	} else if topK <= 0 {
		topK = 5 // default top_k value
	}
	opts := search.Options{TopK: topK, Scope: scope, FilterKind: filterKind, WordsOnly: wordsOnly, MatchCase: matchCase}
	var spec search.ExtFilterSpec
	if extFilterProvided {
		parsed, err := search.ParseExtFilter(extFilter)
		if err != nil {
			return fmt.Errorf("invalid ext filter: %v", err)
		}
		spec = parsed
		opts.ExtFilter = &spec
	}
	pageSize := topK
	if qMode {
		if page < 1 {
			page = 1
		}
		pageSize = 5
		opts.TopK = -1
	}

	wantIdx := true
	wantGrep := false
	if qMode {
		wantIdx = qBackend != "grep"
		wantGrep = qBackend != "idx"
	}
	var report search.SearchReport
	if wantIdx {
		var err error
		report, err = search.SearchMixed(root, q, opts)
		if err != nil {
			return err
		}
	}
	if jsonOut {
		if qMode && wantGrep && !wantIdx {
			grepAll, _, err := search.SearchLiteralScan(root, q, opts, 0)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			return enc.Encode(grepAll)
		}
		enc := json.NewEncoder(os.Stdout)
		return enc.Encode(report.Results)
	}
	extLabel := "default"
	if extFilterProvided {
		if len(spec.Only) > 0 {
			extLabel = strings.Join(sortedKeys(spec.Only), ",")
		} else {
			trimmed := strings.TrimSpace(extFilter)
			if trimmed != "" {
				extLabel = trimmed
			}
		}
	}
	headerTopK := topK
	if headerTopK > 20 {
		headerTopK = 20
	}

	results := report.Results
	headerOpts := format.SearchOptions{
		Scope: scope,
		TopK:  headerTopK,
	}
	if qMode {
		if !wantIdx && !wantGrep {
			return fmt.Errorf("invalid q backend %q", qBackend)
		}
		var idxAll []search.Result
		if wantIdx {
			idxAll = results
		}
		idxTotal, idxOcc := summarizeHitsOcc(idxAll, scope)
		var grepAll []search.Result
		grepTotal, grepOcc := 0, 0
		if wantGrep {
			var err error
			grepAll, _, err = search.SearchLiteralScan(root, q, opts, 0)
			if err != nil {
				return err
			}
			grepTotal, grepOcc = summarizeHitsOcc(grepAll, scope)
		}
		offset := (page - 1) * pageSize
		idxPage := sliceSearchPage(idxAll, offset, pageSize)
		if wantIdx && wantGrep {
			idxEntries := format.EntryLines(idxPage, format.SearchOptions{Scope: scope, TopK: pageSize})
			grepAll = filterLiteralOverlapEntries(idxEntries, grepAll)
			grepTotal, grepOcc = summarizeHitsOcc(grepAll, scope)
		}
		grepPage := sliceSearchPage(grepAll, offset, pageSize)

		headerHits := idxTotal + grepTotal
		headerOcc := idxOcc + grepOcc
		header := buildSearchHeader(headerHits, headerOcc, headerTopK, extLabel, extFilterProvided, filterKind, wordsOnly, matchCase)
		if (wantIdx && idxTotal > offset+pageSize) || (wantGrep && grepTotal > offset+pageSize) {
			header += fmt.Sprintf(" next=p:%d", page+1)
		}
		if _, err := fmt.Fprintln(os.Stdout, header); err != nil {
			return err
		}
		if showScore {
			if wantIdx {
				search.RoundScores(idxPage)
			}
			if wantGrep {
				search.RoundScores(grepPage)
			}
		}
		colorMode, err := format.ParseColorMode(color)
		if err != nil {
			return err
		}
		noColor := os.Getenv("NO_COLOR") != ""
		termDumb := strings.EqualFold(os.Getenv("TERM"), "dumb")
		colorPolicy := format.ResolveColorPolicy(colorMode, noFormat, jsonOut, isTerminal(os.Stdout), noColor, termDumb)
		idxShown, _ := summarizeHitsOccWithCap(idxPage, scope, pageSize)
		grepShown, _ := summarizeHitsOccWithCap(grepPage, scope, pageSize)
		if wantIdx {
			if _, err := fmt.Fprintf(os.Stdout, ">idx %d/%d\n", idxShown, idxTotal); err != nil {
				return err
			}
			if err := format.WriteSearchCompact(os.Stdout, idxPage, format.SearchOptions{
				NoFormat:    noFormat,
				WithScore:   showScore,
				Explain:     explain,
				Scope:       scope,
				TopK:        pageSize,
				ColorPolicy: colorPolicy,
			}); err != nil {
				return err
			}
		}
		if wantGrep {
			if _, err := fmt.Fprintf(os.Stdout, ">grep %d/%d\n", grepShown, grepTotal); err != nil {
				return err
			}
			return format.WriteSearchCompact(os.Stdout, grepPage, format.SearchOptions{
				NoFormat:    noFormat,
				WithScore:   showScore,
				Explain:     explain,
				Scope:       scope,
				TopK:        pageSize,
				ColorPolicy: colorPolicy,
			})
		}
		return nil
	}

	headerHits, headerOcc := format.SummarizeSearchResults(results, headerOpts)
	header := buildSearchHeader(headerHits, headerOcc, headerTopK, extLabel, extFilterProvided, filterKind, wordsOnly, matchCase)
	if _, err := fmt.Fprintln(os.Stdout, header); err != nil {
		return err
	}
	if showScore {
		search.RoundScores(results)
	}
	colorMode, err := format.ParseColorMode(color)
	if err != nil {
		return err
	}
	noColor := os.Getenv("NO_COLOR") != ""
	termDumb := strings.EqualFold(os.Getenv("TERM"), "dumb")
	colorPolicy := format.ResolveColorPolicy(colorMode, noFormat, jsonOut, isTerminal(os.Stdout), noColor, termDumb)
	outputTopK := headerTopK
	if qMode {
		outputTopK = 0
	}
	return format.WriteSearchCompact(os.Stdout, results, format.SearchOptions{
		NoFormat:    noFormat,
		WithScore:   showScore,
		Explain:     explain,
		Scope:       scope,
		TopK:        outputTopK,
		ColorPolicy: colorPolicy,
	})
}

func sliceSearchPage(results []search.Result, offset int, pageSize int) []search.Result {
	if offset < 0 || offset >= len(results) || pageSize <= 0 {
		return nil
	}
	end := offset + pageSize
	if end > len(results) {
		end = len(results)
	}
	return results[offset:end]
}

func filterLiteralOverlapEntries(entries []format.EntryLine, literal []search.Result) []search.Result {
	if len(entries) == 0 || len(literal) == 0 {
		return literal
	}
	linesByPath := make(map[string]map[uint32]struct{}, len(entries))
	for _, entry := range entries {
		if entry.Path == "" || entry.Line == 0 {
			continue
		}
		set, ok := linesByPath[entry.Path]
		if !ok {
			set = make(map[uint32]struct{}, 1)
			linesByPath[entry.Path] = set
		}
		set[entry.Line] = struct{}{}
	}
	filtered := make([]search.Result, 0, len(literal))
	for _, res := range literal {
		line := res.MatchLine
		if line == 0 {
			line = res.StartLine
		}
		if line == 0 {
			filtered = append(filtered, res)
			continue
		}
		if set, ok := linesByPath[res.Path]; ok {
			if _, hit := set[line]; hit {
				continue
			}
		}
		filtered = append(filtered, res)
	}
	return filtered
}

func summarizeHitsOcc(results []search.Result, scope bool) (int, int) {
	return format.SummarizeSearchResults(results, format.SearchOptions{Scope: scope, TopK: 0})
}

func summarizeHitsOccWithCap(results []search.Result, scope bool, topK int) (int, int) {
	return format.SummarizeSearchResults(results, format.SearchOptions{Scope: scope, TopK: topK})
}

func buildSearchHeader(hits int, occ int, topK int, extLabel string, extFilterProvided bool, filterKind string, wordsOnly bool, matchCase bool) string {
	header := fmt.Sprintf(">hits=%d topk=%d", hits, topK)
	if occ > hits {
		header += fmt.Sprintf(" occ=%d", occ)
	}
	if extFilterProvided {
		header += fmt.Sprintf(" ext=%s", extLabel)
	}
	flags := make([]string, 0, 4)
	if filterKind == "dec" {
		flags = append(flags, "dec")
	}
	if filterKind == "use" {
		flags = append(flags, "use")
	}
	if wordsOnly {
		flags = append(flags, "w")
	}
	if matchCase {
		flags = append(flags, "cc")
	}
	if len(flags) > 0 {
		header += " | " + strings.Join(flags, " ")
	}
	return header
}

func sortedKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func runFetch(root string, ids []uint32, maxLines int) error {
	if len(ids) == 0 {
		return fmt.Errorf("at least one id is required")
	}
	results, err := fetch.Fetch(root, ids, maxLines)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	return enc.Encode(results)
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
	if _, err := fmt.Printf("Version: %s\nBuild time: %s\nCommit: %s\n", version, buildTime, commit); err != nil {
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
	return root, nil
}
