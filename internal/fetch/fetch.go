package fetch

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func resolvePath(rootReal string, chunkPath string) (string, error) {
	if filepath.IsAbs(chunkPath) {
		return "", fmt.Errorf("absolute paths are not allowed")
	}
	// Reject any explicit path traversal segments ("..") in the original input.
	// Do this before filepath.Clean so inputs like "a/../b" are rejected per plan.
	raw := filepath.FromSlash(chunkPath)
	if hasDotDotSegment(raw) {
		return "", fmt.Errorf("path traversal detected")
	}
	clean := filepath.Clean(raw)
	if clean == "." || clean == "" {
		return "", fmt.Errorf("invalid path")
	}
	if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path traversal detected")
	}
	full := filepath.Join(rootReal, clean)
	fullReal, err := filepath.EvalSymlinks(full)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("file not found")
		}
		return "", err
	}
	separator := string(os.PathSeparator)
	if fullReal != rootReal && !strings.HasPrefix(fullReal, rootReal+separator) {
		return "", fmt.Errorf("path escapes root")
	}
	return fullReal, nil
}

// ResolvePath resolves a repository-relative path while preventing path traversal.
func ResolvePath(root string, path string) (string, error) {
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("resolve root: %w", err)
	}
	return resolvePath(rootReal, path)
}

// ResolvePathWithRoot resolves a repository-relative path with a pre-resolved root.
func ResolvePathWithRoot(rootReal string, path string) (string, error) {
	return resolvePath(rootReal, path)
}

func hasDotDotSegment(p string) bool {
	// Treat both '/' and '\' as separators so we can reliably detect traversal
	// attempts regardless of platform or client path formatting.
	for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return true
		}
	}
	return false
}
