package profile

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type phpProfile struct{}

func newPHPProfile() Profile {
	return phpProfile{}
}

func (phpProfile) ID() string {
	return "php"
}

func (phpProfile) Detect(ctx DetectContext) (bool, error) {
	const composerDepth = 2
	const phpDepth = 6
	const phpThreshold = 5

	foundComposer, hasRequirePHP, err := scanComposerRequirePHP(ctx.Root, composerDepth)
	if err != nil {
		return false, err
	}
	if hasRequirePHP {
		return true, nil
	}
	if foundComposer {
		foundPHP, err := scanForPHP(ctx.Root, phpDepth)
		if err != nil {
			return false, err
		}
		return foundPHP, nil
	}
	count, err := countPHPFiles(ctx.Root, phpThreshold)
	if err != nil {
		return false, err
	}
	return count >= phpThreshold, nil
}

func (phpProfile) Rules() Rules {
	return Rules{
		ScanIgnore: []string{
			"vendor/",
		},
		IncludeExt: []string{".php"},
		Tokenize: TokenizeRules{
			PathStripExts: []string{".php"},
		},
	}
}

func scanComposerRequirePHP(root string, maxDepth int) (bool, bool, error) {
	foundComposer := false
	hasRequire := false
	stop := fs.SkipAll
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relDepth, err := depthFromRoot(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if relDepth > maxDepth {
				return filepath.SkipDir
			}
			if isIgnoredDetectDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if relDepth > maxDepth {
			return nil
		}
		if strings.EqualFold(d.Name(), "composer.json") {
			foundComposer = true
			ok, err := composerHasRequirePHP(path)
			if err != nil {
				return err
			}
			if ok {
				hasRequire = true
				return stop
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, stop) {
		return false, false, err
	}
	return foundComposer, hasRequire, nil
}

func scanForPHP(root string, maxDepth int) (bool, error) {
	found := false
	stop := fs.SkipAll
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relDepth, err := depthFromRoot(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if relDepth > maxDepth {
				return filepath.SkipDir
			}
			if isIgnoredDetectDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if relDepth > maxDepth {
			return nil
		}
		if strings.EqualFold(filepath.Ext(d.Name()), ".php") {
			found = true
			return stop
		}
		return nil
	})
	if err != nil && !errors.Is(err, stop) {
		return false, err
	}
	return found, nil
}

func countPHPFiles(root string, threshold int) (int, error) {
	count := 0
	stop := fs.SkipAll
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if isIgnoredDetectDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(d.Name()), ".php") {
			count++
			if count >= threshold {
				return stop
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, stop) {
		return 0, err
	}
	return count, nil
}

func composerHasRequirePHP(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		return false, nil
	}
	requireRaw, ok := root["require"]
	if !ok {
		return false, nil
	}
	require, ok := requireRaw.(map[string]any)
	if !ok {
		return false, nil
	}
	_, ok = require["php"]
	return ok, nil
}

func depthFromRoot(root string, path string) (int, error) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return 0, err
	}
	if rel == "." {
		return 0, nil
	}
	parts := strings.Split(rel, string(os.PathSeparator))
	return len(parts) - 1, nil
}

func isIgnoredDetectDir(name string) bool {
	switch name {
	case ".git", ".repodex", "vendor":
		return true
	default:
		return false
	}
}
