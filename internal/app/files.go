package app

import (
	"fmt"
	"os"
	pathpkg "path"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/store"
)

func runFiles(root string, glob string, extSpec string, extProvided bool, limit int) error {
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
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, entry.Path)
	}
	filtered, err := filterIndexedPaths(paths, extSet, glob, limit)
	if err != nil {
		return err
	}
	for _, path := range filtered {
		if _, err := fmt.Fprintln(os.Stdout, path); err != nil {
			return err
		}
	}
	return nil
}

func filterIndexedPaths(paths []string, extSet map[string]struct{}, glob string, limit int) ([]string, error) {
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
	sort.Strings(out)
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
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
