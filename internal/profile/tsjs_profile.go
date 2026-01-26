package profile

import (
	"fmt"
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
	exts := map[string]struct{}{
		".js":  {},
		".jsx": {},
		".mjs": {},
		".cjs": {},
	}
	count, err := countFilesWithExtensions(ctx.Root, exts, 1000, skipDirNames(DefaultProfileDetectionSkipDirs...))
	if err != nil {
		return DetectionOutcome{}, err
	}
	matched := count > 0
	if !matched {
		return DetectionOutcome{Matched: false}, nil
	}
	parts := make([]string, 0, 2)
	if count > 0 {
		parts = append(parts, fmt.Sprintf("%d js files counted", count))
	}
	reason := strings.Join(parts, "; ")
	if reason == "" {
		reason = "js artifacts detected"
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
		IncludeExt: []string{".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"},
		Tokenize: TokenizeRules{
			PathStripSuffixes: []string{".d.ts.map", ".d.tsx", ".d.ts", ".d.mts", ".d.cts"},
			PathStripExts:     []string{".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"},
		},
	}
}
