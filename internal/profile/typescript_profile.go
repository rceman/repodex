package profile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type typescriptProfile struct{}

const (
	typescriptCountLimit  = 1000
	typescriptCountThresh = 5
)

func newTypeScriptProfile() Profile {
	return typescriptProfile{}
}

func (typescriptProfile) ID() string {
	return "typescript"
}

func (typescriptProfile) Detect(ctx DetectContext) (DetectionOutcome, error) {
	strong, weak, err := findTypeScriptManifest(ctx.Root, 3)
	if err != nil {
		return DetectionOutcome{}, err
	}
	count, err := countTypeScriptFiles(ctx.Root, typescriptCountLimit)
	if err != nil {
		return DetectionOutcome{}, err
	}
	matched := strong != "" || weak != "" || count >= typescriptCountThresh
	if !matched {
		return DetectionOutcome{Matched: false, MatchCount: count}, nil
	}
	parts := make([]string, 0, 2)
	if strong != "" {
		parts = append(parts, fmt.Sprintf("%s present", strong))
	} else if weak != "" {
		parts = append(parts, fmt.Sprintf("%s present", weak))
	}
	if count > 0 {
		parts = append(parts, fmt.Sprintf("%d .ts files counted", count))
	}
	reason := strings.Join(parts, "; ")
	if reason == "" {
		reason = "typescript artifacts detected"
	}
	return DetectionOutcome{
		Matched:    true,
		Reason:     reason,
		MatchCount: count,
	}, nil
}

func (typescriptProfile) Rules() Rules {
	return Rules{
		ScanIgnore: []string{
			"**/*.map",
			"**/*.min.js",
			"**/*.min.mjs",
			"**/*.min.cjs",
			"**/*.min.css",
			"**/*.min.svg",
			"**/*.bundle.js",
			"**/*.bundle.mjs",
			"**/*.bundle.cjs",
			"**/*.bundle.css",
			"**/*.chunk.js",
			"**/*.chunk.mjs",
			"**/*.chunk.cjs",
			"**/*.chunk.css",
		},
		IncludeExt: []string{".ts", ".tsx", ".mts", ".cts"},
		Tokenize: TokenizeRules{
			PathStripSuffixes: []string{".d.ts.map", ".d.tsx", ".d.ts", ".d.mts", ".d.cts"},
			PathStripExts:     []string{".ts", ".tsx", ".mts", ".cts"},
		},
	}
}

func findTypeScriptManifest(root string, maxDepth int) (string, string, error) {
	manifests := []string{
		"tsconfig.json",
		"tsconfig.base.json",
		"tsconfig.build.json",
	}
	manifestSet := make(map[string]struct{}, len(manifests))
	for _, name := range manifests {
		manifestSet[strings.ToLower(name)] = struct{}{}
	}
	var strong string
	var weak string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relDepth, err := typescriptDepthFromRoot(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if relDepth > maxDepth {
				return filepath.SkipDir
			}
			if isIgnoredTypeScriptDetectDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if relDepth > maxDepth {
			return nil
		}
		name := strings.ToLower(d.Name())
		if _, ok := manifestSet[name]; ok {
			if relDepth <= 1 {
				strong = d.Name()
				return fs.SkipAll
			}
			if relDepth == 2 && weak == "" {
				weak = d.Name()
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.SkipAll) {
		return "", "", err
	}
	return strong, weak, nil
}

func countTypeScriptFiles(root string, limit int) (int, error) {
	exts := map[string]struct{}{".ts": {}, ".tsx": {}, ".mts": {}, ".cts": {}}
	return countFilesWithExtensions(root, exts, limit, isIgnoredTypeScriptDetectDir)
}

func isIgnoredTypeScriptDetectDir(name string) bool {
	switch name {
	case ".git", ".repodex", "vendor", "node_modules", "dist", "build", "out",
		".next", ".nuxt", ".svelte-kit", ".astro", ".vite", ".turbo", ".vercel",
		".parcel-cache", ".cache":
		return true
	default:
		return false
	}
}

func typescriptDepthFromRoot(root string, path string) (int, error) {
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
