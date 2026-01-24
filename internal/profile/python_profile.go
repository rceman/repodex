package profile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type pythonProfile struct{}

func newPythonProfile() Profile {
	return pythonProfile{}
}

func (pythonProfile) ID() string {
	return "python"
}

func (pythonProfile) Detect(ctx DetectContext) (DetectionOutcome, error) {
	const (
		manifestDepth             = 2
		pythonThresholdNoManifest = 20
		pythonCountLimit          = 1000
	)

	strongManifest, weakManifest, err := findPythonManifest(ctx.Root, manifestDepth)
	if err != nil {
		return DetectionOutcome{}, err
	}
	count, err := countPythonFiles(ctx.Root, pythonCountLimit)
	if err != nil {
		return DetectionOutcome{}, err
	}

	parts := make([]string, 0, 2)
	switch {
	case strongManifest != "" && count >= 1:
		parts = append(parts, fmt.Sprintf("%s present", strongManifest))
	case weakManifest != "" && count >= 1:
		parts = append(parts, fmt.Sprintf("%s present", weakManifest))
	case strongManifest == "" && weakManifest == "" && count >= pythonThresholdNoManifest:
		parts = append(parts, fmt.Sprintf("%d .py files found (>= %d threshold)", count, pythonThresholdNoManifest))
	}
	if len(parts) == 0 {
		return DetectionOutcome{Matched: false, MatchCount: count}, nil
	}
	if count > 0 {
		parts = append(parts, fmt.Sprintf("%d .py files counted", count))
	}
	reason := strings.Join(parts, "; ")
	return DetectionOutcome{
		Matched:    true,
		Reason:     reason,
		MatchCount: count,
	}, nil
}

func (pythonProfile) Rules() Rules {
	return Rules{
		ScanIgnore: []string{
			"**/__pycache__/",
			"**/*.pyc",
			"**/*.pyo",
			"**/*.pyd",
			".venv/",
			"venv/",
			"env/",
			".tox/",
			".mypy_cache/",
			".pytest_cache/",
			".ruff_cache/",
			".eggs/",
			"build/",
			"dist/",
			"**/*.egg-info/",
		},
		IncludeExt: []string{".py", ".pyi", ".pyw"},
		Tokenize: TokenizeRules{
			PathStripExts: []string{".py", ".pyi", ".pyw"},
			StopWords: []string{
				"and", "as", "assert", "break", "class", "continue", "def", "del",
				"elif", "else", "except", "false", "finally", "for", "from", "global",
				"if", "import", "in", "is", "lambda", "none", "nonlocal", "not", "or",
				"pass", "raise", "return", "true", "try", "while", "with", "yield",
				"async", "await", "match", "case",
				"self", "cls",
			},
		},
	}
}

func findPythonManifest(root string, maxDepth int) (string, string, error) {
	manifests := []string{
		"pyproject.toml",
		"requirements.txt",
		"requirements.in",
		"setup.py",
		"setup.cfg",
		"pipfile",
		"pipfile.lock",
		"poetry.lock",
		"uv.lock",
		"pyrightconfig.json",
		"environment.yml",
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
		relDepth, err := pythonDepthFromRoot(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if relDepth > maxDepth {
				return filepath.SkipDir
			}
			if isIgnoredPythonDetectDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if relDepth > maxDepth {
			return nil
		}
		name := strings.ToLower(d.Name())
		_, ok := manifestSet[name]
		if ok {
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

func countPythonFiles(root string, limit int) (int, error) {
	exts := map[string]struct{}{".py": {}, ".pyi": {}, ".pyw": {}}
	return countFilesWithExtensions(root, exts, limit, isIgnoredPythonDetectDir)
}

func isIgnoredPythonDetectDir(name string) bool {
	switch name {
	case ".git", ".repodex", "vendor", "node_modules", "dist", "build", "out",
		".venv", "venv", "env", ".tox", ".mypy_cache", ".pytest_cache", ".ruff_cache",
		"__pycache__", ".eggs":
		return true
	default:
		return strings.HasSuffix(name, ".egg-info")
	}
}

func pythonDepthFromRoot(root string, path string) (int, error) {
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
