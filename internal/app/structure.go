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
)

func runStructure(root, path string) error {
	fullPath, err := fetch.ResolvePath(root, path)
	if err != nil {
		return err
	}
	src, err := os.ReadFile(fullPath)
	if err != nil {
		return err
	}

	ext := strings.ToLower(filepath.Ext(path))
	var entries []lang.StructureEntry
	switch ext {
	case ".go":
		entries, err = golang.GoStructureExtractor{}.Structure(path, src)
	default:
		return fmt.Errorf("structure: unsupported file type: %s", path)
	}
	if err != nil {
		return err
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

	maxRangeLen := 0
	for _, entry := range entries {
		rangeCore := fmt.Sprintf("%d-%d", entry.StartLine, entry.EndLine)
		if len(rangeCore) > maxRangeLen {
			maxRangeLen = len(rangeCore)
		}
	}

	for _, entry := range entries {
		rangeCore := fmt.Sprintf("%d-%d", entry.StartLine, entry.EndLine)
		rangeStr := fmt.Sprintf("%*s:", maxRangeLen, rangeCore)
		if _, err := fmt.Fprintf(os.Stdout, "%s %s\n", rangeStr, entry.Signature); err != nil {
			return err
		}
	}
	return nil
}
