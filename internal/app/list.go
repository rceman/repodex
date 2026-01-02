package app

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/textutil"
)

type listEntry struct {
	start int
	end   int
	line  string
}

func runList(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a file", path)
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	normalized := textutil.NormalizeNewlinesBytes(src)
	lines := strings.Split(string(normalized), "\n")

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return err
	}
	entries := make([]listEntry, 0, len(file.Decls))
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		start := fset.Position(fn.Pos()).Line
		end := start
		if fn.Body != nil {
			end = fset.Position(fn.Body.Rbrace).Line
		}
		if start <= 0 || end <= 0 || end < start {
			continue
		}
		if start > len(lines) {
			return fmt.Errorf("start line %d out of range for %s", start, path)
		}
		if end > len(lines) {
			return fmt.Errorf("end line %d out of range for %s", end, path)
		}
		entries = append(entries, listEntry{
			start: start,
			end:   end,
			line:  strings.TrimSpace(lines[start-1]),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].start != entries[j].start {
			return entries[i].start < entries[j].start
		}
		return entries[i].end < entries[j].end
	})
	for _, entry := range entries {
		if _, err := fmt.Fprintf(os.Stdout, "%d-%d: %s\n", entry.start, entry.end, entry.line); err != nil {
			return err
		}
	}
	return nil
}
