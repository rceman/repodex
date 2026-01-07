package app

import (
	"fmt"
	"os"
	pathpkg "path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/store"
)

func runFiles(root string, glob string, extSpec string, extProvided bool) error {
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	entries, err := index.LoadFileEntries(store.FilesPath(root))
	if err != nil {
		return err
	}
	glob, err = expandFilesGlob(root, glob)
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
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, entry.Path)
	}
	filtered, err := filterIndexedPaths(paths, extSet, glob)
	if err != nil {
		return err
	}
	chunks, err := index.LoadChunkEntries(store.ChunksPath(root))
	if err != nil {
		return err
	}
	lineCounts := collectLineCounts(chunks)
	list := make([]fileLine, 0, len(filtered))
	for _, path := range filtered {
		list = append(list, fileLine{path: path, lines: lineCounts[path]})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].lines != list[j].lines {
			return list[i].lines < list[j].lines
		}
		return list[i].path < list[j].path
	})
	for _, item := range list {
		if _, err := fmt.Fprintf(os.Stdout, "%s\n", formatLineWithSeparator(int(item.lines), item.path, cfg.LinesSeparator)); err != nil {
			return err
		}
	}
	return nil
}

type fileLine struct {
	path  string
	lines uint32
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
