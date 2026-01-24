package scan

import (
	"strings"

	"github.com/memkit/repodex/internal/profile"
)

type pattern struct {
	value   string
	negate  bool
	dirOnly bool
}

type IgnoreMatcher struct {
	patterns []pattern
}

func NewIgnoreMatcher(patterns []string) IgnoreMatcher {
	var compiled []pattern
	for _, raw := range patterns {
		if raw == "" {
			continue
		}
		negate := strings.HasPrefix(raw, "!")
		value := strings.TrimPrefix(raw, "!")
		dirOnly := strings.HasSuffix(value, "/")
		normalized := strings.TrimSuffix(value, "/")
		if dirOnly {
			if !strings.HasPrefix(normalized, "**/") {
				normalized = "**/" + normalized
			}
			if !strings.HasSuffix(normalized, "/**") {
				normalized = normalized + "/**"
			}
		}
		compiled = append(compiled, pattern{
			value:   normalized,
			negate:  negate,
			dirOnly: dirOnly,
		})
	}
	return IgnoreMatcher{patterns: compiled}
}

func (m IgnoreMatcher) ShouldIgnore(path string, isDir bool) bool {
	ignored := false
	for _, p := range m.patterns {
		if p.matches(path, isDir) {
			ignored = !p.negate
		}
	}
	return ignored
}

func (p pattern) matches(path string, isDir bool) bool {
	match, err := profile.GlobMatch(p.value, path)
	if err == nil && match {
		return true
	}
	if p.dirOnly {
		return isDir && path == p.value
	}
	return false
}
