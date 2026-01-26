package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type svelteProfile struct{}

func newSvelteProfile() Profile {
	return svelteProfile{}
}

func (svelteProfile) ID() string {
	return "svelte"
}

func (svelteProfile) Detect(ctx DetectContext) (DetectionOutcome, error) {
	const (
		manifestDepth          = 3
		svelteThresholdNoMatch = 10
		svelteCountLimit       = 1000
	)

	strongManifest, weakManifest, err := findSvelteManifest(ctx.Root, manifestDepth)
	if err != nil {
		return DetectionOutcome{}, err
	}
	count, err := countSvelteFiles(ctx.Root, svelteCountLimit)
	if err != nil {
		return DetectionOutcome{}, err
	}

	parts := make([]string, 0, 2)
	switch {
	case strongManifest != "" && count >= 1:
		parts = append(parts, fmt.Sprintf("%s present", strongManifest))
	case weakManifest != "" && count >= 1:
		parts = append(parts, fmt.Sprintf("%s present", weakManifest))
	case strongManifest == "" && weakManifest == "" && count >= svelteThresholdNoMatch:
		parts = append(parts, fmt.Sprintf("%d .svelte files found (>= %d threshold)", count, svelteThresholdNoMatch))
	}
	if len(parts) == 0 {
		return DetectionOutcome{Matched: false, MatchCount: count}, nil
	}
	if count > 0 {
		parts = append(parts, fmt.Sprintf("%d .svelte files counted", count))
	}
	reason := strings.Join(parts, "; ")
	return DetectionOutcome{
		Matched:    true,
		Reason:     reason,
		MatchCount: count,
	}, nil
}

func (svelteProfile) Rules() Rules {
	return Rules{
		ScanIgnore: []string{
			"node_modules/",
			"dist/",
			"build/",
			"out/",
			".svelte-kit/",
			".vercel/",
			".netlify/",
			".cache/",
			".turbo/",
			".vite/",
		},
		IncludeExt: []string{".svelte"},
		Tokenize: TokenizeRules{
			PathStripExts: []string{".svelte"},
			StopWords: []string{
				"export", "let", "const", "function", "return", "if", "else", "for", "while",
				"each", "await", "async", "class", "import", "from", "default",
			},
		},
	}
}

func findSvelteManifest(root string, maxDepth int) (string, string, error) {
	strongNames := map[string]struct{}{
		"svelte.config.js": {},
		"svelte.config.ts": {},
	}
	viteNames := map[string]struct{}{
		"vite.config.js":  {},
		"vite.config.ts":  {},
		"vite.config.mjs": {},
		"vite.config.cjs": {},
	}
	var strong string
	var weak string

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relDepth, rel, err := svelteDepthFromRoot(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if relDepth > maxDepth {
				return filepath.SkipDir
			}
			if isIgnoredSvelteDetectDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if relDepth > maxDepth {
			return nil
		}
		name := strings.ToLower(d.Name())
		if _, ok := strongNames[name]; ok {
			if relDepth <= 1 {
				strong = d.Name()
				return fs.SkipAll
			}
			if weak == "" {
				weak = d.Name()
			}
			return nil
		}
		if name == "package.json" {
			hasSvelte, err := packageHasSvelte(path)
			if err != nil {
				return err
			}
			if hasSvelte {
				if relDepth <= 1 {
					strong = d.Name()
					return fs.SkipAll
				}
				if weak == "" {
					weak = d.Name()
				}
			}
			return nil
		}
		if _, ok := viteNames[name]; ok && weak == "" {
			hasSvelte, err := viteHasSveltePlugin(path)
			if err != nil {
				return err
			}
			if hasSvelte {
				weak = d.Name()
			}
		}
		if rel == "" {
			return nil
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.SkipAll) {
		return "", "", err
	}
	return strong, weak, nil
}

func countSvelteFiles(root string, limit int) (int, error) {
	exts := map[string]struct{}{".svelte": {}}
	return countFilesWithExtensions(root, exts, limit, isIgnoredSvelteDetectDir)
}

func isIgnoredSvelteDetectDir(name string) bool {
	switch name {
	case ".git", ".repodex", "vendor", "node_modules", "dist", "build", "out",
		".svelte-kit", ".vercel", ".netlify", ".cache", ".turbo", ".vite":
		return true
	default:
		return false
	}
}

func svelteDepthFromRoot(root string, path string) (int, string, error) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return 0, "", err
	}
	if rel == "." {
		return 0, rel, nil
	}
	parts := strings.Split(rel, string(os.PathSeparator))
	return len(parts) - 1, filepath.ToSlash(rel), nil
}

func packageHasSvelte(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	var payload struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return false, nil
	}
	if hasSvelteDep(payload.Dependencies) || hasSvelteDep(payload.DevDependencies) {
		return true, nil
	}
	return false, nil
}

func hasSvelteDep(deps map[string]string) bool {
	if deps == nil {
		return false
	}
	if _, ok := deps["svelte"]; ok {
		return true
	}
	if _, ok := deps["@sveltejs/kit"]; ok {
		return true
	}
	return false
}

func viteHasSveltePlugin(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	lower := strings.ToLower(string(data))
	if strings.Contains(lower, "vite-plugin-svelte") || strings.Contains(lower, "@sveltejs/vite-plugin-svelte") {
		return true, nil
	}
	return false, nil
}
