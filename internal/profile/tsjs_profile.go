package profile

import (
	"fmt"
	"os"
	"strings"
)

type tsjsProfile struct{}

func newTSJSProfile() Profile {
	return tsjsProfile{}
}

func (tsjsProfile) ID() string {
	return "ts_js"
}

func (tsjsProfile) Detect(ctx DetectContext) (DetectionOutcome, error) {
	tsconfigFound := false
	txPath := ctx.Join("tsconfig.json")
	if _, err := os.Stat(txPath); err == nil {
		tsconfigFound = true
	} else if !os.IsNotExist(err) {
		return DetectionOutcome{}, err
	}

	exts := map[string]struct{}{
		".ts":  {},
		".tsx": {},
		".js":  {},
		".jsx": {},
		".mjs": {},
		".cjs": {},
	}
	count, err := countFilesWithExtensions(ctx.Root, exts, 1000, skipDirNames(DefaultProfileDetectionSkipDirs...))
	if err != nil {
		return DetectionOutcome{}, err
	}
	matched := tsconfigFound || count > 0
	if !matched {
		return DetectionOutcome{Matched: false}, nil
	}
	parts := make([]string, 0, 2)
	if tsconfigFound {
		parts = append(parts, "tsconfig.json present")
	}
	if count > 0 {
		parts = append(parts, fmt.Sprintf("%d ts/js files counted", count))
	}
	reason := strings.Join(parts, "; ")
	if reason == "" {
		reason = "ts/js artifacts detected"
	}
	return DetectionOutcome{
		Matched:    true,
		Reason:     reason,
		MatchCount: count,
	}, nil
}

func (tsjsProfile) Rules() Rules {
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
		IncludeExt: []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs"},
		Tokenize: TokenizeRules{
			PathStripSuffixes: []string{".d.ts.map", ".d.tsx", ".d.ts"},
			PathStripExts:     []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs"},
		},
	}
}
