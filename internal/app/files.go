package app

import (
	"fmt"
	"os"
	pathpkg "path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/scan"
	"github.com/memkit/repodex/internal/store"
)

// ensureIndex heals the missing-index first-run case: when index artifacts are
// absent it attempts a sync; when they exist it is a fast no-op. Failure to
// sync surfaces an actionable message instead of a raw OS path error.
func ensureIndex(root string) error {
	if _, err := os.Stat(store.FilesPath(root)); err == nil {
		// Existence alone is not proof: an interrupted writer can leave a
		// truncated artifact. Validate loadability; a corrupt generation is
		// rebuilt instead of served stale.
		if _, loadErr := index.LoadFileEntries(store.FilesPath(root)); loadErr == nil {
			return nil
		}
		_, _ = fmt.Fprintf(os.Stderr, "index artifacts corrupt or incomplete; rebuilding\n")
	}
	if _, err := os.Stat(store.ConfigPath(root)); err != nil {
		if bootErr := autoBootstrap(root); bootErr != nil {
			return fmt.Errorf("repodex is not configured for this repo: %v", bootErr)
		}
	}
	if syncErr := runIndexSync(root); syncErr != nil {
		return fmt.Errorf("repodex index is missing; run `repodex sync` first (auto-sync attempt failed: %v)", syncErr)
	}
	return nil
}

func runFiles(root string, glob string, extSpec string, extProvided bool, tree bool, showLines bool) error {
	if err := ensureIndex(root); err != nil {
		return err
	}
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	entries, err := index.LoadFileEntries(store.FilesPath(root))
	if err != nil {
		return err
	}
	var extSet map[string]struct{}
	if extProvided {
		extSet, err = parseFilesExts(extSpec)
		if err != nil {
			return fmt.Errorf("invalid ext filter: %v", err)
		}
	}
	glob, err = expandFilesGlob(root, glob)
	if err != nil {
		return err
	}

	rawGlob := strings.TrimSpace(glob)
	directFile, nameFallback, err := resolveFilesTarget(root, rawGlob)
	if err != nil {
		return err
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, entry.Path)
	}
	lineCounts := map[string]uint32{}
	if showLines {
		chunks, err := index.LoadChunkEntries(store.ChunksPath(root))
		if err != nil {
			return err
		}
		lineCounts = collectLineCounts(chunks)
	}

	indexedSet := make(map[string]struct{}, len(paths))
	for _, path := range paths {
		indexedSet[path] = struct{}{}
	}

	matcher, hasMatcher, err := loadGitignoreMatcher(root)
	if err != nil {
		return err
	}

	if directFile != "" {
		return writeDirectFile(root, cfg, directFile, indexedSet, lineCounts, extSet, matcher, hasMatcher, tree, showLines)
	}

	repoFiles, err := listRepoFiles(root, matcher, hasMatcher)
	if err != nil {
		return err
	}

	if nameFallback != "" {
		return writeNameMatches(root, cfg, nameFallback, indexedSet, lineCounts, extSet, repoFiles, tree, showLines)
	}

	filtered, err := filterIndexedPaths(paths, extSet, glob)
	if err != nil {
		return err
	}
	indexedList := make([]fileLine, 0, len(filtered))
	for _, path := range filtered {
		indexedList = append(indexedList, fileLine{path: path, lines: lineCounts[path]})
	}
	otherList, err := filterOtherFiles(root, repoFiles, indexedSet, extSet, glob, showLines)
	if err != nil {
		return err
	}
	if tree {
		return writeTreeFiles(cfg, indexedList, otherList, showLines)
	}
	return writeGroupedFiles(cfg, indexedList, otherList, showLines)
}

type fileLine struct {
	path  string
	lines uint32
}

func resolveFilesTarget(root string, raw string) (string, string, error) {
	if raw == "" || hasGlobWildcard(raw) {
		return "", "", nil
	}
	trimmed := strings.TrimSuffix(raw, "/")
	if trimmed == "" {
		return "", "", nil
	}
	full := filepath.Join(root, filepath.FromSlash(trimmed))
	info, err := os.Stat(full)
	if err != nil {
		if os.IsNotExist(err) {
			return "", pathpkg.Base(trimmed), nil
		}
		return "", "", err
	}
	if info.IsDir() {
		return "", "", nil
	}
	return normalizeGlob(trimmed), "", nil
}

func filterOtherFiles(root string, repoFiles []string, indexedSet map[string]struct{}, extSet map[string]struct{}, glob string, showLines bool) ([]fileLine, error) {
	normalizedGlob := ""
	if glob != "" {
		normalizedGlob = normalizeGlob(glob)
	}
	out := make([]fileLine, 0, len(repoFiles))
	for _, path := range repoFiles {
		if _, ok := indexedSet[path]; ok {
			continue
		}
		if len(extSet) > 0 && !matchExt(path, extSet) {
			continue
		}
		if normalizedGlob != "" {
			ok, err := profile.GlobMatch(normalizedGlob, path)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
		}
		var lines uint32
		if showLines {
			count, err := countLines(filepath.Join(root, filepath.FromSlash(path)))
			if err != nil {
				continue
			}
			lines = uint32(count)
		}
		out = append(out, fileLine{path: path, lines: lines})
	}
	return out, nil
}

func listRepoFiles(root string, matcher scan.IgnoreMatcher, hasMatcher bool) ([]string, error) {
	out := make([]string, 0, 256)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if isHardExcludedPath(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if hasMatcher && matcher.ShouldIgnore(rel, d.IsDir()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		out = append(out, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func loadGitignoreMatcher(root string) (scan.IgnoreMatcher, bool, error) {
	path := filepath.Join(root, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return scan.IgnoreMatcher{}, false, nil
		}
		return scan.IgnoreMatcher{}, false, err
	}
	lines := strings.Split(string(data), "\n")
	patterns := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		negate := strings.HasPrefix(trimmed, "!")
		value := strings.TrimPrefix(trimmed, "!")
		value = filepath.ToSlash(value)
		if !strings.Contains(value, "/") {
			value = "**/" + value
		}
		if negate {
			value = "!" + value
		}
		patterns = append(patterns, value)
	}
	if len(patterns) == 0 {
		return scan.IgnoreMatcher{}, false, nil
	}
	return scan.NewIgnoreMatcher(patterns), true, nil
}

func isHardExcludedPath(rel string) bool {
	if rel == ".repodex" || strings.HasPrefix(rel, ".repodex/") {
		return true
	}
	if rel == ".git" || strings.HasPrefix(rel, ".git/") {
		return true
	}
	if rel == ".gitignore" {
		return true
	}
	return false
}

func writeDirectFile(root string, cfg config.Config, path string, indexedSet map[string]struct{}, lineCounts map[string]uint32, extSet map[string]struct{}, matcher scan.IgnoreMatcher, hasMatcher bool, tree bool, showLines bool) error {
	if len(extSet) > 0 && !matchExt(path, extSet) {
		return nil
	}
	indexedList := []fileLine{}
	otherList := []fileLine{}
	if _, ok := indexedSet[path]; ok {
		indexedList = append(indexedList, fileLine{path: path, lines: lineCounts[path]})
	} else {
		if hasMatcher && matcher.ShouldIgnore(path, false) {
			return nil
		}
		var lines uint32
		if showLines {
			count, err := countLines(filepath.Join(root, filepath.FromSlash(path)))
			if err == nil {
				lines = uint32(count)
			} else {
				lines = 0
			}
		}
		otherList = append(otherList, fileLine{path: path, lines: lines})
	}
	if tree {
		return writeTreeFiles(cfg, indexedList, otherList, showLines)
	}
	return writeGroupedFiles(cfg, indexedList, otherList, showLines)
}

func writeNameMatches(root string, cfg config.Config, name string, indexedSet map[string]struct{}, lineCounts map[string]uint32, extSet map[string]struct{}, repoFiles []string, tree bool, showLines bool) error {
	indexedList := []fileLine{}
	otherList := []fileLine{}
	for _, path := range repoFiles {
		if pathpkg.Base(path) != name {
			continue
		}
		if len(extSet) > 0 && !matchExt(path, extSet) {
			continue
		}
		if _, ok := indexedSet[path]; ok {
			indexedList = append(indexedList, fileLine{path: path, lines: lineCounts[path]})
			continue
		}
		var lines uint32
		if showLines {
			count, err := countLines(filepath.Join(root, filepath.FromSlash(path)))
			if err != nil {
				continue
			}
			lines = uint32(count)
		}
		otherList = append(otherList, fileLine{path: path, lines: lines})
	}
	if tree {
		return writeTreeFiles(cfg, indexedList, otherList, showLines)
	}
	return writeGroupedFiles(cfg, indexedList, otherList, showLines)
}

func writeGroupedFiles(cfg config.Config, indexedList []fileLine, otherList []fileLine, showLines bool) error {
	sortFileLines(indexedList, showLines)
	sortFileLines(otherList, showLines)
	if len(indexedList) > 0 {
		if _, err := fmt.Fprintln(os.Stdout, "INDEX"); err != nil {
			return err
		}
		if err := writeFileLines(cfg, indexedList, showLines); err != nil {
			return err
		}
	}
	if len(otherList) > 0 {
		if _, err := fmt.Fprintln(os.Stdout, "OTHER"); err != nil {
			return err
		}
		if err := writeFileLines(cfg, otherList, showLines); err != nil {
			return err
		}
	}
	return nil
}

type treeNode struct {
	name  string
	dirs  map[string]*treeNode
	files map[string]uint32
}

func writeTreeFiles(cfg config.Config, indexedList []fileLine, otherList []fileLine, showLines bool) error {
	root := &treeNode{
		dirs:  make(map[string]*treeNode),
		files: make(map[string]uint32),
	}
	addFileLine := func(item fileLine) {
		parts := strings.Split(filepath.ToSlash(item.path), "/")
		node := root
		for i := 0; i < len(parts)-1; i++ {
			part := parts[i]
			if part == "" {
				continue
			}
			next := node.dirs[part]
			if next == nil {
				next = &treeNode{name: part, dirs: make(map[string]*treeNode), files: make(map[string]uint32)}
				node.dirs[part] = next
			}
			node = next
		}
		base := parts[len(parts)-1]
		if base == "" {
			return
		}
		node.files[base] = item.lines
	}
	for _, item := range indexedList {
		addFileLine(item)
	}
	for _, item := range otherList {
		addFileLine(item)
	}
	if _, err := fmt.Fprintln(os.Stdout, "DOTS:DEPTH FOLDER"); err != nil {
		return err
	}
	return writeTreeNode(cfg, root, 0, showLines)
}

func writeTreeNode(cfg config.Config, node *treeNode, depth int, showLines bool) error {
	dirNames := make([]string, 0, len(node.dirs))
	for name := range node.dirs {
		dirNames = append(dirNames, name)
	}
	sort.Strings(dirNames)
	for _, name := range dirNames {
		if _, err := fmt.Fprintf(os.Stdout, "%s %s\n", strings.Repeat(".", depth+1), name); err != nil {
			return err
		}
		if err := writeTreeNode(cfg, node.dirs[name], depth+1, showLines); err != nil {
			return err
		}
	}
	fileNames := make([]string, 0, len(node.files))
	for name := range node.files {
		fileNames = append(fileNames, name)
	}
	sort.Strings(fileNames)
	for _, name := range fileNames {
		if showLines {
			if _, err := fmt.Fprintf(os.Stdout, "%s\n", formatLineWithSeparator(int(node.files[name]), name, cfg.LinesSeparator)); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintln(os.Stdout, name); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeFileLines(cfg config.Config, list []fileLine, showLines bool) error {
	for _, item := range list {
		if showLines {
			if _, err := fmt.Fprintf(os.Stdout, "%s\n", formatLineWithSeparator(int(item.lines), item.path, cfg.LinesSeparator)); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintln(os.Stdout, item.path); err != nil {
			return err
		}
	}
	return nil
}

func sortFileLines(list []fileLine, showLines bool) {
	sort.Slice(list, func(i, j int) bool {
		if showLines && list[i].lines != list[j].lines {
			return list[i].lines < list[j].lines
		}
		return list[i].path < list[j].path
	})
}

func filterIndexedPaths(paths []string, extSet map[string]struct{}, glob string) ([]string, error) {
	normalizedGlob := ""
	if glob != "" {
		normalizedGlob = normalizeGlob(glob)
	}
	out := make([]string, 0, len(paths))
	for _, item := range paths {
		if len(extSet) > 0 && !matchExt(item, extSet) {
			continue
		}
		if normalizedGlob != "" {
			ok, err := profile.GlobMatch(normalizedGlob, item)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func expandFilesGlob(root, glob string) (string, error) {
	if glob == "" || hasGlobWildcard(glob) {
		return glob, nil
	}
	trimmed := strings.TrimSuffix(glob, "/")
	if trimmed == "" {
		return glob, nil
	}
	full := filepath.Join(root, filepath.FromSlash(trimmed))
	info, err := os.Stat(full)
	if err != nil {
		if os.IsNotExist(err) {
			return glob, nil
		}
		return "", err
	}
	if !info.IsDir() {
		return glob, nil
	}
	normalized := normalizeGlob(trimmed)
	return normalized + "/**", nil
}

func hasGlobWildcard(glob string) bool {
	return strings.ContainsAny(glob, "*?[")
}

func collectLineCounts(chunks []index.ChunkEntry) map[string]uint32 {
	out := make(map[string]uint32, len(chunks))
	for _, ch := range chunks {
		if ch.EndLine > out[ch.Path] {
			out[ch.Path] = ch.EndLine
		}
	}
	return out
}

func normalizeGlob(glob string) string {
	return strings.ReplaceAll(glob, "\\", "/")
}

func parseFilesExts(spec string) (map[string]struct{}, error) {
	raw := strings.TrimSpace(spec)
	if raw == "" {
		return nil, fmt.Errorf("empty extension list")
	}
	tokens := strings.Split(raw, ",")
	out := make(map[string]struct{})
	for _, token := range tokens {
		item := strings.TrimSpace(token)
		if item == "" {
			continue
		}
		normalized := strings.TrimPrefix(item, ".")
		normalized = strings.TrimSpace(strings.ToLower(normalized))
		if normalized == "" {
			return nil, fmt.Errorf("invalid extension %q", item)
		}
		out[normalized] = struct{}{}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty extension list")
	}
	return out, nil
}

func matchExt(path string, exts map[string]struct{}) bool {
	ext := strings.TrimPrefix(pathpkg.Ext(path), ".")
	if ext == "" {
		return false
	}
	_, ok := exts[strings.ToLower(ext)]
	return ok
}
