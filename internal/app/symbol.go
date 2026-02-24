package app

import (
	"fmt"
	"os"

	"github.com/memkit/repodex/internal/fetch"
	"github.com/memkit/repodex/internal/lang"
)

func runSymbol(root, path string, line int) error {
	entries, err := structureEntries(root, path)
	if err != nil {
		return err
	}
	entry, ok := findEnclosingEntry(entries, line)
	if !ok {
		_, err := fmt.Fprintln(os.Stdout, "line no symbol")
		return err
	}
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	fullPath, err := fetch.ResolvePath(root, path)
	if err != nil {
		return err
	}
	if err := printSymbolLines(fullPath, entry.StartLine, entry.EndLine, cfg.LinesSeparator); err != nil {
		return err
	}
	recordHotAccess(root, path, hotEventSymbol)
	return nil
}

func findEnclosingEntry(entries []lang.StructureEntry, line int) (lang.StructureEntry, bool) {
	var best lang.StructureEntry
	bestSpan := 0
	found := false
	for _, entry := range entries {
		if line < entry.StartLine || line > entry.EndLine {
			continue
		}
		span := entry.EndLine - entry.StartLine
		if !found || span < bestSpan || (span == bestSpan && entry.StartLine < best.StartLine) {
			best = entry
			bestSpan = span
			found = true
		}
	}
	return best, found
}

func printSymbolLines(path string, start int, end int, sep string) error {
	if start <= 0 || end < start {
		return nil
	}
	_, err := scanNormalizedLines(path, func(lineNo int, line string) error {
		if lineNo < start || lineNo > end {
			return nil
		}
		if _, err := fmt.Fprintf(os.Stdout, "%s\n", formatLineWithSeparator(lineNo, line, sep)); err != nil {
			return err
		}
		return nil
	})
	return err
}
