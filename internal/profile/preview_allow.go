package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PreviewAllow describes allowlisted preview paths.
type PreviewAllow struct {
	Paths []string
	dirs  map[string]struct{}
	files map[string]struct{}
}

func ResolvePreviewAllow(root string, allow []string) (PreviewAllow, error) {
	if len(allow) == 0 {
		return PreviewAllow{}, nil
	}
	resolved := PreviewAllow{
		Paths: make([]string, 0, len(allow)),
		dirs:  make(map[string]struct{}),
		files: make(map[string]struct{}),
	}
	for _, raw := range allow {
		item := strings.TrimSuffix(filepath.ToSlash(raw), "/")
		if item == "" {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(item))
		info, err := os.Stat(full)
		if err != nil {
			if os.IsNotExist(err) {
				return PreviewAllow{}, fmt.Errorf("preview_allow path not found: %s", item)
			}
			return PreviewAllow{}, err
		}
		resolved.Paths = append(resolved.Paths, item)
		if info.IsDir() {
			resolved.dirs[item] = struct{}{}
		} else {
			resolved.files[item] = struct{}{}
		}
	}
	return resolved, nil
}

func applyPreviewAllow(patterns []string, allow PreviewAllow) []string {
	if len(allow.Paths) == 0 {
		return patterns
	}
	out := append([]string{}, patterns...)
	for _, item := range allow.Paths {
		if _, ok := allow.dirs[item]; ok {
			out = append(out, "!"+item, "!"+item+"/**")
			continue
		}
		if _, ok := allow.files[item]; ok {
			out = append(out, "!"+item)
		}
	}
	return out
}

// PreviewAllowed reports whether a path is included by the allowlist.
func (p PreviewAllow) PreviewAllowed(path string) bool {
	if len(p.Paths) == 0 {
		return false
	}
	normalized := filepath.ToSlash(path)
	for _, item := range p.Paths {
		if _, ok := p.dirs[item]; ok {
			if normalized == item || strings.HasPrefix(normalized, item+"/") {
				return true
			}
			continue
		}
		if _, ok := p.files[item]; ok && normalized == item {
			return true
		}
	}
	return false
}

// PreviewAllowsPrefix reports whether an allowlisted path is under the prefix.
func (p PreviewAllow) PreviewAllowsPrefix(prefix string) bool {
	if len(p.Paths) == 0 {
		return false
	}
	normalized := strings.TrimSuffix(filepath.ToSlash(prefix), "/")
	if normalized == "" {
		return false
	}
	for _, item := range p.Paths {
		if item == normalized || strings.HasPrefix(item, normalized+"/") {
			return true
		}
	}
	return false
}
