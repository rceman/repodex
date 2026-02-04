package app

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/lang"
	golang "github.com/memkit/repodex/internal/lang/go"
	php "github.com/memkit/repodex/internal/lang/php"
	"github.com/memkit/repodex/internal/lang/python"
	rust "github.com/memkit/repodex/internal/lang/rust"
	svelte "github.com/memkit/repodex/internal/lang/svelte"
	ts "github.com/memkit/repodex/internal/lang/ts"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/scan"
	"github.com/memkit/repodex/internal/store"
	"github.com/memkit/repodex/internal/treesitter"
)

func runMap(root string, format string, mapPath string) error {
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	treesitter.SetCacheDir(root)
	configureSvelteFromConfig(cfg)
	content, tokens, err := buildMapWithTokens(root, format, cfg.CompressSingleLineRanges, cfg.MapSingleLineNoRange, mapPath)
	if err != nil {
		return err
	}
	if err := writeMapHeader(os.Stdout, content, tokens); err != nil {
		return err
	}
	_, err = io.WriteString(os.Stdout, content)
	return err
}

func runMapSnapshot(root string, format string, mapPath string) error {
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	treesitter.SetCacheDir(root)
	configureSvelteFromConfig(cfg)
	content, tokens, err := buildMapWithTokens(root, format, cfg.CompressSingleLineRanges, cfg.MapSingleLineNoRange, mapPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		return err
	}
	snapshotPath := mapSnapshotPath(root, mapPath)
	if err := os.WriteFile(snapshotPath, []byte(content), 0o644); err != nil {
		return err
	}
	if err := writeMapHeader(os.Stdout, content, tokens); err != nil {
		return err
	}
	_, err = io.WriteString(os.Stdout, content)
	return err
}

func runMapSnapshotSync(root string, format string, mapPath string) error {
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	treesitter.SetCacheDir(root)
	configureSvelteFromConfig(cfg)
	content, err := buildMap(root, format, cfg.CompressSingleLineRanges, cfg.MapSingleLineNoRange, mapPath)
	if err != nil {
		return err
	}
	snapshotPath := mapSnapshotPath(root, mapPath)
	snapshot, err := os.ReadFile(snapshotPath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
				return err
			}
			return os.WriteFile(snapshotPath, []byte(content), 0o644)
		}
		return err
	}
	diff, err := buildMapDiff(string(snapshot), content)
	if err != nil {
		return err
	}
	if diff == "" {
		return nil
	}
	if countNonEmptyLines(diff) > countNonEmptyLines(content) {
		_, err := fmt.Fprintln(os.Stdout, "run `repodex map` ; broken sync")
		return err
	}
	if _, err := io.WriteString(os.Stdout, diff); err != nil {
		return err
	}
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		return err
	}
	return os.WriteFile(snapshotPath, []byte(content), 0o644)
}

func buildMap(root string, format string, compressRanges bool, noRangeSeparator bool, mapPath string) (string, error) {
	result, err := buildMapInternal(root, format, compressRanges, noRangeSeparator, mapPath)
	if err != nil {
		return "", err
	}
	return result.content, nil
}

func buildMapWithTokens(root string, format string, compressRanges bool, noRangeSeparator bool, mapPath string) (string, int64, error) {
	result, err := buildMapInternal(root, format, compressRanges, noRangeSeparator, mapPath)
	if err != nil {
		return "", 0, err
	}
	tokens, err := resolveMapTokens(root, mapTokensKey, mapHash16(result.content), result.content)
	if err != nil {
		return "", 0, err
	}
	return result.content, tokens, nil
}

type mapBuildResult struct {
	content string
}

func buildMapInternal(root string, format string, compressRanges bool, noRangeSeparator bool, mapPath string) (mapBuildResult, error) {
	if _, err := store.LoadMeta(store.MetaPath(root)); err != nil {
		return mapBuildResult{}, err
	}
	entries, err := index.LoadFileEntries(store.FilesPath(root))
	if err != nil {
		return mapBuildResult{}, err
	}
	allow, err := loadPreviewAllow(root)
	if err != nil {
		return mapBuildResult{}, err
	}
	var matcher scan.IgnoreMatcher
	hasMatcher := false
	userCfg, _, err := config.LoadUserConfig(store.ConfigPath(root))
	if err != nil {
		if !os.IsNotExist(err) {
			return mapBuildResult{}, err
		}
	} else {
		cfg, profiles, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
		if err != nil {
			return mapBuildResult{}, err
		}
		rules, err := profile.BuildEffectiveRules(root, profiles, cfg)
		if err != nil {
			return mapBuildResult{}, err
		}
		matcher = scan.NewIgnoreMatcher(rules.ScanIgnore)
		hasMatcher = true
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, entry.Path)
	}
	sort.Strings(paths)

	scopePrefix := normalizeMapPath(mapPath)

	var builder strings.Builder
	for _, path := range paths {
		if scopePrefix != "" && !matchesMapScope(path, scopePrefix) {
			continue
		}
		if hasMatcher && matcher.ShouldIgnore(path, false) {
			continue
		}
		if shouldSkipVendor(path, allow) {
			continue
		}
		fullPath := filepath.Join(root, path)
		lineCount, err := countLines(fullPath)
		if err != nil {
			return mapBuildResult{}, err
		}
		if _, err := fmt.Fprintf(&builder, "-%s:%d\n", path, lineCount); err != nil {
			return mapBuildResult{}, err
		}
		ext := strings.ToLower(filepath.Ext(path))
		switch ext {
		case ".go", ".php", ".py", ".pyi", ".pyw", ".rs", ".svelte", ".ts", ".tsx":
			src, err := os.ReadFile(fullPath)
			if err != nil {
				return mapBuildResult{}, err
			}
			var entries []lang.StructureEntry
			if ext == ".go" {
				entries, err = golang.GoStructureExtractor{}.Structure(path, src)
			} else if ext == ".php" {
				entries, err = php.PHPStructureExtractor{}.Structure(path, src)
			} else if ext == ".svelte" {
				entries, err = svelte.SvelteStructureExtractor{}.Structure(path, src)
			} else if ext == ".rs" {
				entries, err = rust.RustStructureExtractor{}.Structure(path, src)
			} else if ext == ".ts" || ext == ".tsx" {
				entries, err = ts.TSStructureExtractor{}.Structure(path, src)
			} else {
				entries, err = python.PythonStructureExtractor{}.Structure(path, src)
			}
			if err != nil {
				return mapBuildResult{}, err
			}
			if err := writeStructureEntries(&builder, entries, format, compressRanges, noRangeSeparator); err != nil {
				return mapBuildResult{}, err
			}
		}
	}
	return mapBuildResult{
		content: builder.String(),
	}, nil
}

func normalizeMapPath(value string) string {
	if value == "" {
		return ""
	}
	normalized := filepath.ToSlash(strings.TrimSpace(value))
	normalized = strings.TrimPrefix(normalized, "./")
	normalized = strings.TrimSuffix(normalized, "/")
	return normalized
}

func matchesMapScope(path string, scope string) bool {
	if path == scope {
		return true
	}
	return strings.HasPrefix(path, scope+"/")
}

func mapSnapshotPath(root string, mapPath string) string {
	if mapPath == "" {
		return store.MapSnapshotPath(root)
	}
	normalized := normalizeMapPath(mapPath)
	if normalized == "" {
		return store.MapSnapshotPath(root)
	}
	return store.MapSnapshotPathFor(root, normalized)
}

func resolveMapTokens(root string, key string, mapHash string, content string) (int64, error) {
	cache, err := loadMapTokensCache(root)
	if err != nil {
		return 0, err
	}
	if cached, ok := cache[key]; ok && cached.Hash == mapHash {
		return cached.Tokens, nil
	}
	tokens, err := computeMapTokens(content)
	if err != nil {
		return 0, err
	}
	cache[key] = mapTokensEntry{
		Hash:   mapHash,
		Tokens: tokens,
	}
	if err := writeMapTokensCache(root, cache); err != nil {
		return 0, err
	}
	return tokens, nil
}

func writeMapHeader(w io.Writer, content string, tokens int64) error {
	_, err := fmt.Fprintf(w, ">map_hash=%s tokens%d\n", mapHash16(content), tokens)
	return err
}

func mapHash16(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])[:16]
}

func countNonEmptyLines(text string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		count++
	}
	return count
}

func writeStructureEntries(w io.Writer, entries []lang.StructureEntry, format string, compressRanges bool, noRangeSeparator bool) error {
	for _, entry := range entries {
		line := formatStructureEntryLine(entry, format, compressRanges, noRangeSeparator)
		if _, err := fmt.Fprintf(w, "%s\n", line); err != nil {
			return err
		}
	}
	return nil
}

func shouldSkipVendor(path string, allow profile.PreviewAllow) bool {
	if !isVendorPath(path) {
		return false
	}
	return !allow.PreviewAllowed(path)
}

func isVendorPath(path string) bool {
	normalized := filepath.ToSlash(path)
	if strings.HasPrefix(normalized, "vendor/") {
		return true
	}
	return strings.Contains(normalized, "/vendor/")
}

func buildMapDiff(oldMap, newMap string) (string, error) {
	oldParsed, err := parseMapText(oldMap)
	if err != nil {
		return "", err
	}
	newParsed, err := parseMapText(newMap)
	if err != nil {
		return "", err
	}

	paths := make([]string, 0, len(oldParsed)+len(newParsed))
	seen := make(map[string]struct{})
	for path := range oldParsed {
		seen[path] = struct{}{}
	}
	for path := range newParsed {
		seen[path] = struct{}{}
	}
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	var builder strings.Builder
	for _, path := range paths {
		removed, added := diffEntryLines(oldParsed[path], newParsed[path])
		if len(removed) == 0 && len(added) == 0 {
			continue
		}
		if _, err := fmt.Fprintf(&builder, "@@ -%s\n", path); err != nil {
			return "", err
		}
		for _, line := range removed {
			if _, err := fmt.Fprintf(&builder, "- %s\n", line); err != nil {
				return "", err
			}
		}
		for _, line := range added {
			if _, err := fmt.Fprintf(&builder, "+ %s\n", line); err != nil {
				return "", err
			}
		}
	}
	return builder.String(), nil
}

func parseMapText(text string) (map[string][]string, error) {
	out := make(map[string][]string)
	scanner := bufio.NewScanner(strings.NewReader(text))
	current := ""
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "-") {
			header := strings.TrimPrefix(line, "-")
			path, lineCount, ok := parseMapHeader(header)
			current = path
			if _, ok := out[current]; !ok {
				out[current] = nil
			}
			if ok {
				out[current] = append(out[current], fmt.Sprintf("lines=%d", lineCount))
			}
			continue
		}
		if current == "" {
			continue
		}
		out[current] = append(out[current], line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func parseMapHeader(header string) (string, int, bool) {
	idx := strings.LastIndex(header, ":")
	if idx == -1 {
		return header, 0, false
	}
	value := header[idx+1:]
	if value == "" {
		return header, 0, false
	}
	count, err := strconv.Atoi(value)
	if err != nil {
		return header, 0, false
	}
	if count < 0 {
		return header, 0, false
	}
	return header[:idx], count, true
}

func diffEntryLines(oldLines, newLines []string) ([]string, []string) {
	oldSet := make(map[string]struct{}, len(oldLines))
	for _, line := range oldLines {
		oldSet[line] = struct{}{}
	}
	newSet := make(map[string]struct{}, len(newLines))
	for _, line := range newLines {
		newSet[line] = struct{}{}
	}
	removed := make([]string, 0)
	for _, line := range oldLines {
		if _, ok := newSet[line]; !ok {
			removed = append(removed, line)
		}
	}
	added := make([]string, 0)
	for _, line := range newLines {
		if _, ok := oldSet[line]; !ok {
			added = append(added, line)
		}
	}
	sort.Strings(removed)
	sort.Strings(added)
	return removed, added
}
