package search

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type goScopeProcessor struct{}

func (goScopeProcessor) SupportsPath(path string) bool {
	return strings.HasSuffix(path, ".go")
}

func (goScopeProcessor) EnrichFile(root string, path string) (FileScope, error) {
	return parseGoFuncScopes(root, path)
}

func parseGoFuncScopes(root string, relPath string) (FileScope, error) {
	abs := filepath.Join(root, filepath.FromSlash(relPath))
	src, err := os.ReadFile(abs)
	if err != nil {
		return FileScope{}, err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, abs, src, 0)
	if err != nil {
		return FileScope{}, err
	}
	scopes := make([]funcScope, 0, len(file.Decls))
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		start := fset.Position(fn.Pos()).Line
		end := fset.Position(fn.End()).Line
		if start <= 0 || end <= 0 || end < start {
			continue
		}
		scopes = append(scopes, funcScope{
			start: uint32(start),
			end:   uint32(end),
			name:  fn.Name.Name,
			kind:  "func",
		})
	}
	sort.Slice(scopes, func(i, j int) bool {
		if scopes[i].start != scopes[j].start {
			return scopes[i].start < scopes[j].start
		}
		return scopes[i].end < scopes[j].end
	})
	return FileScope{Functions: scopes}, nil
}
