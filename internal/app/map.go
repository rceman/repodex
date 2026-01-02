package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/lang"
	golang "github.com/memkit/repodex/internal/lang/go"
	"github.com/memkit/repodex/internal/store"
)

func runMap(root string) error {
	if _, err := store.LoadMeta(store.MetaPath(root)); err != nil {
		return err
	}
	entries, err := index.LoadFileEntries(store.FilesPath(root))
	if err != nil {
		return err
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, entry.Path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		if _, err := fmt.Fprintf(os.Stdout, "-%s\n", path); err != nil {
			return err
		}
		if !strings.HasSuffix(path, ".go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		entries, err := golang.GoStructureExtractor{}.Structure(path, src)
		if err != nil {
			return err
		}
		if err := writeStructureEntries(entries); err != nil {
			return err
		}
	}
	return nil
}

func writeStructureEntries(entries []lang.StructureEntry) error {
	for _, entry := range entries {
		if _, err := fmt.Fprintf(os.Stdout, "%d-%d: %s\n", entry.StartLine, entry.EndLine, entry.Signature); err != nil {
			return err
		}
	}
	return nil
}
