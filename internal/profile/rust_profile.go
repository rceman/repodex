package profile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type rustProfile struct{}

func newRustProfile() Profile {
	return rustProfile{}
}

func (rustProfile) ID() string {
	return "rust"
}

func (rustProfile) Detect(ctx DetectContext) (DetectionOutcome, error) {
	const (
		manifestDepth        = 3
		rustThresholdNoMatch = 20
		rustCountLimit       = 1000
	)

	strongManifest, weakManifest, cargoLock, hasCargoToml, err := findRustManifest(ctx.Root, manifestDepth)
	if err != nil {
		return DetectionOutcome{}, err
	}
	count, err := countRustFiles(ctx.Root, rustCountLimit)
	if err != nil {
		return DetectionOutcome{}, err
	}

	parts := make([]string, 0, 3)
	switch {
	case strongManifest != "" && count >= 1:
		parts = append(parts, fmt.Sprintf("%s present", strongManifest))
	case weakManifest != "" && count >= 1:
		parts = append(parts, fmt.Sprintf("%s present", weakManifest))
	case strongManifest == "" && weakManifest == "" && count >= rustThresholdNoMatch:
		parts = append(parts, fmt.Sprintf("%d .rs files found (>= %d threshold)", count, rustThresholdNoMatch))
	}
	if len(parts) == 0 {
		return DetectionOutcome{Matched: false, MatchCount: count}, nil
	}
	if cargoLock && hasCargoToml {
		parts = append(parts, "Cargo.lock present")
	}
	if count > 0 {
		parts = append(parts, fmt.Sprintf("%d .rs files counted", count))
	}
	reason := strings.Join(parts, "; ")
	return DetectionOutcome{
		Matched:    true,
		Reason:     reason,
		MatchCount: count,
	}, nil
}

func (rustProfile) Rules() Rules {
	return Rules{
		ScanIgnore: []string{
			"target/",
			"**/target/",
			".cargo/registry/",
			".cargo/git/",
			"**/*.rlib",
			"**/*.rmeta",
			"**/*.rs.bk",
			"**/*.rs~",
		},
		IncludeExt: []string{".rs"},
		Tokenize: TokenizeRules{
			PathStripExts: []string{".rs"},
			StopWords: []string{
				"as", "break", "const", "continue", "crate", "else", "enum", "extern",
				"false", "fn", "for", "if", "impl", "in", "let", "loop", "match",
				"mod", "move", "mut", "pub", "ref", "return", "self", "static",
				"struct", "super", "trait", "true", "type", "unsafe", "use", "where",
				"while", "async", "await", "dyn",
			},
		},
	}
}

func findRustManifest(root string, maxDepth int) (string, string, bool, bool, error) {
	manifests := map[string]struct{}{
		"cargo.toml":          {},
		"rust-toolchain":      {},
		"rust-toolchain.toml": {},
	}
	var strong string
	var weak string
	cargoLock := false
	hasCargoToml := false

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relDepth, rel, err := rustDepthFromRoot(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if relDepth > maxDepth {
				return filepath.SkipDir
			}
			if rustShouldSkipDetectDir(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if relDepth > maxDepth {
			return nil
		}
		name := strings.ToLower(d.Name())
		if name == "cargo.lock" {
			cargoLock = true
		}
		if _, ok := manifests[name]; ok {
			if name == "cargo.toml" {
				hasCargoToml = true
			}
			if relDepth <= 1 {
				strong = d.Name()
				return fs.SkipAll
			}
			if relDepth <= maxDepth && weak == "" {
				weak = d.Name()
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.SkipAll) {
		return "", "", false, false, err
	}
	return strong, weak, cargoLock, hasCargoToml, nil
}

func countRustFiles(root string, limit int) (int, error) {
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
		relDepth, rel, err := rustDepthFromRoot(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if rustShouldSkipDetectDir(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		_ = relDepth
		if limit > 0 && count >= limit {
			return errStopCounting
		}
		if strings.ToLower(filepath.Ext(d.Name())) == ".rs" {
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

func rustShouldSkipDetectDir(rel string) bool {
	if rel == "." {
		return false
	}
	normalized := filepath.ToSlash(rel)
	parts := strings.Split(normalized, "/")
	for i, part := range parts {
		if part == "target" {
			return true
		}
		if part == ".cargo" && i+1 < len(parts) {
			next := parts[i+1]
			if next == "registry" || next == "git" {
				return true
			}
		}
		for _, skip := range DefaultProfileDetectionSkipDirs {
			if part == skip {
				return true
			}
		}
	}
	return false
}

func rustDepthFromRoot(root string, path string) (int, string, error) {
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
