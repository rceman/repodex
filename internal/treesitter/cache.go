package treesitter

import (
	"path/filepath"

	"github.com/memkit/repodex/internal/store"
)

var cacheDir string

// SetCacheDir overrides the default cache directory for embedded tree-sitter CLIs.
func SetCacheDir(root string) {
	cacheDir = filepath.Join(store.Dir(root), "tree_sitter")
}

// CacheDir returns the configured cache directory (if set).
func CacheDir() string {
	return cacheDir
}
