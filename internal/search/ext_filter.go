package search

import (
	"fmt"
	"strings"
)

// ExtFilterSpec describes extension filter behavior.
type ExtFilterSpec struct {
	Only map[string]struct{}
	Adds map[string]struct{}
	Dels map[string]struct{}
}

// ParseExtFilter parses an ext:<spec> value into a filter description.
func ParseExtFilter(spec string) (ExtFilterSpec, error) {
	var out ExtFilterSpec
	raw := strings.TrimSpace(spec)
	if raw == "" {
		return out, fmt.Errorf("empty extension list")
	}
	tokens := strings.Split(raw, ",")
	hasOnly := false
	hasPrefixed := false
	for _, token := range tokens {
		item := strings.TrimSpace(token)
		if item == "" {
			continue
		}
		switch item[0] {
		case '+', '-':
			hasPrefixed = true
			if hasOnly {
				return out, fmt.Errorf("cannot mix only-mode with add/remove tokens")
			}
			ext := normalizeExtToken(item[1:])
			if ext == "" {
				return out, fmt.Errorf("missing extension in %q", item)
			}
			if item[0] == '+' {
				if out.Adds == nil {
					out.Adds = make(map[string]struct{})
				}
				out.Adds[ext] = struct{}{}
			} else {
				if out.Dels == nil {
					out.Dels = make(map[string]struct{})
				}
				out.Dels[ext] = struct{}{}
			}
		default:
			hasOnly = true
			if hasPrefixed {
				return out, fmt.Errorf("cannot mix only-mode with add/remove tokens")
			}
			ext := normalizeExtToken(item)
			if ext == "" {
				continue
			}
			if out.Only == nil {
				out.Only = make(map[string]struct{})
			}
			out.Only[ext] = struct{}{}
		}
	}
	if len(out.Only) == 0 && len(out.Adds) == 0 && len(out.Dels) == 0 {
		return out, fmt.Errorf("empty extension list")
	}
	return out, nil
}

func normalizeExtToken(ext string) string {
	trimmed := strings.TrimSpace(ext)
	if trimmed == "" {
		return ""
	}
	trimmed = strings.TrimPrefix(trimmed, ".")
	trimmed = strings.ToLower(trimmed)
	return trimmed
}

func allowedExtsFromSpec(defaultExts []string, spec ExtFilterSpec) map[string]struct{} {
	if spec.Only != nil {
		out := make(map[string]struct{}, len(spec.Only))
		for ext := range spec.Only {
			out[ext] = struct{}{}
		}
		return out
	}
	out := make(map[string]struct{}, len(defaultExts)+len(spec.Adds))
	for _, ext := range defaultExts {
		normalized := normalizeExtToken(ext)
		if normalized == "" {
			continue
		}
		out[normalized] = struct{}{}
	}
	for ext := range spec.Adds {
		out[ext] = struct{}{}
	}
	for ext := range spec.Dels {
		delete(out, ext)
	}
	return out
}
