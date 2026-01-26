package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/fetch"
	"github.com/memkit/repodex/internal/lang"
	golang "github.com/memkit/repodex/internal/lang/go"
	php "github.com/memkit/repodex/internal/lang/php"
	python "github.com/memkit/repodex/internal/lang/python"
	rust "github.com/memkit/repodex/internal/lang/rust"
	svelte "github.com/memkit/repodex/internal/lang/svelte"
	ts "github.com/memkit/repodex/internal/lang/ts"
)

func structureEntries(root, path string) ([]lang.StructureEntry, error) {
	fullPath, err := fetch.ResolvePath(root, path)
	if err != nil {
		return nil, err
	}
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return nil, err
	}
	allow, err := loadPreviewAllow(root)
	if err != nil {
		return nil, err
	}
	if isVendorPath(path) && !allow.PreviewAllowed(path) {
		return nil, fmt.Errorf("structure: vendor path not allowed: %s", path)
	}
	src, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, err
	}

	ext := strings.ToLower(filepath.Ext(path))
	var entries []lang.StructureEntry
	switch ext {
	case ".go":
		entries, err = golang.GoStructureExtractor{}.Structure(path, src)
	case ".php":
		entries, err = php.PHPStructureExtractor{}.Structure(path, src)
	case ".py", ".pyi", ".pyw":
		entries, err = python.PythonStructureExtractor{}.Structure(path, src)
	case ".rs":
		entries, err = rust.RustStructureExtractor{}.Structure(path, src)
	case ".svelte":
		configureSvelteFromConfig(cfg)
		entries, err = svelte.SvelteStructureExtractor{}.Structure(path, src)
	case ".ts", ".tsx":
		entries, err = ts.TSStructureExtractor{}.Structure(path, src)
	default:
		return nil, fmt.Errorf("structure: unsupported file type: %s", path)
	}
	if err != nil {
		return nil, err
	}
	if ext == ".svelte" || ext == ".ts" || ext == ".tsx" || ext == ".mts" || ext == ".cts" {
		return entries, nil
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].StartLine != entries[j].StartLine {
			return entries[i].StartLine < entries[j].StartLine
		}
		if entries[i].Name != entries[j].Name {
			return entries[i].Name < entries[j].Name
		}
		return entries[i].Signature < entries[j].Signature
	})
	return entries, nil
}
