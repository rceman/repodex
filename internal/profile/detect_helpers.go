package profile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// DefaultProfileDetectionSkipDirs lists folders we never scan for profile detection.
// Add to this when another directory should be globally excluded from detectors.
var DefaultProfileDetectionSkipDirs = []string{
	".git",
	".repodex",
	"vendor",
	"node_modules",
	"dist",
	"build",
	"out",
}

var errStopCounting = errors.New("profile: stop counting matches")

func countFilesWithExtensions(root string, exts map[string]struct{}, limit int, skipDir func(string) bool) (int, error) {
	count := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsPermission(err) {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			return err
		}
		if d.IsDir() {
			if skipDir != nil && skipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if limit > 0 && count >= limit {
			return errStopCounting
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if _, ok := exts[ext]; ok {
			count++
			if limit > 0 && count >= limit {
				return errStopCounting
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, errStopCounting) {
		return 0, err
	}
	if limit > 0 && count >= limit {
		return limit, nil
	}
	return count, nil
}

func skipDirNames(names ...string) func(string) bool {
	if len(names) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(names))
	for _, name := range names {
		set[name] = struct{}{}
	}
	return func(name string) bool {
		_, ok := set[name]
		return ok
	}
}
