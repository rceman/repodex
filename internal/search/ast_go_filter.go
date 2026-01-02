package search

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

type GoFuncDecl struct {
	Name      string
	StartLine int
	EndLine   int
}

type GoCallSite struct {
	Callee string
	Line   int
}

type parsedGoInfo struct {
	declsByLine map[int][]GoFuncDecl
	callsByLine map[int][]GoCallSite
}

func applyGoFilters(root string, results []Result, query string, opts Options) []Result {
	if root == "" || len(results) == 0 {
		return results
	}
	if opts.FilterKind == "" && !opts.WordsOnly && !opts.MatchCase {
		return results
	}

	cache := make(map[string]parsedGoInfo)
	unsupported := make(map[string]bool)
	filtered := make([]Result, 0, len(results))
	lowerQuery := ""
	if !opts.MatchCase && !opts.WordsOnly {
		lowerQuery = strings.ToLower(query)
	}

	for _, r := range results {
		isGo := strings.HasSuffix(r.Path, ".go")
		if !isGo {
			if opts.FilterKind == "dec" || opts.FilterKind == "use" {
				continue
			}
			if opts.WordsOnly || opts.MatchCase {
				filtered = append(filtered, r)
				continue
			}
			filtered = append(filtered, r)
			continue
		}

		info, ok := loadGoInfo(root, r.Path, cache, unsupported)
		if !ok {
			continue
		}

		line := int(r.MatchLine)
		if line == 0 {
			line = int(r.StartLine)
		}
		if line <= 0 {
			continue
		}

		switch opts.FilterKind {
		case "dec":
			if declLineMatches(info.declsByLine[line], query, lowerQuery, opts.WordsOnly, opts.MatchCase) {
				filtered = append(filtered, r)
			}
		case "use":
			if callLineMatches(info.callsByLine[line], query, lowerQuery, opts.WordsOnly, opts.MatchCase) {
				filtered = append(filtered, r)
			}
		default:
			if opts.WordsOnly || opts.MatchCase {
				if declLineMatches(info.declsByLine[line], query, lowerQuery, opts.WordsOnly, opts.MatchCase) ||
					callLineMatches(info.callsByLine[line], query, lowerQuery, opts.WordsOnly, opts.MatchCase) {
					filtered = append(filtered, r)
				}
				continue
			}
			filtered = append(filtered, r)
		}
	}

	return filtered
}

func loadGoInfo(root string, relPath string, cache map[string]parsedGoInfo, unsupported map[string]bool) (parsedGoInfo, bool) {
	if info, ok := cache[relPath]; ok {
		return info, true
	}
	if unsupported[relPath] {
		return parsedGoInfo{}, false
	}
	info, ok := parseGoInfo(root, relPath)
	if !ok {
		unsupported[relPath] = true
		return parsedGoInfo{}, false
	}
	cache[relPath] = info
	return info, true
}

func parseGoInfo(root string, relPath string) (parsedGoInfo, bool) {
	abs := filepath.Join(root, filepath.FromSlash(relPath))
	src, err := os.ReadFile(abs)
	if err != nil {
		return parsedGoInfo{}, false
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, abs, src, 0)
	if err != nil {
		return parsedGoInfo{}, false
	}

	info := parsedGoInfo{
		declsByLine: make(map[int][]GoFuncDecl),
		callsByLine: make(map[int][]GoCallSite),
	}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name == nil {
			continue
		}
		start := fset.Position(fn.Pos()).Line
		end := fset.Position(fn.End()).Line
		if start <= 0 || end <= 0 || end < start {
			continue
		}
		info.declsByLine[start] = append(info.declsByLine[start], GoFuncDecl{
			Name:      fn.Name.Name,
			StartLine: start,
			EndLine:   end,
		})
	}

	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		callee := ""
		switch fn := call.Fun.(type) {
		case *ast.Ident:
			callee = fn.Name
		case *ast.SelectorExpr:
			callee = fn.Sel.Name
		}
		if callee == "" {
			return true
		}
		line := fset.Position(call.Pos()).Line
		if line <= 0 {
			return true
		}
		info.callsByLine[line] = append(info.callsByLine[line], GoCallSite{
			Callee: callee,
			Line:   line,
		})
		return true
	})

	return info, true
}

func declLineMatches(decls []GoFuncDecl, query string, lowerQuery string, wordsOnly bool, matchCase bool) bool {
	for _, decl := range decls {
		if identifierMatches(decl.Name, query, lowerQuery, wordsOnly, matchCase) {
			return true
		}
	}
	return false
}

func callLineMatches(calls []GoCallSite, query string, lowerQuery string, wordsOnly bool, matchCase bool) bool {
	for _, call := range calls {
		if identifierMatches(call.Callee, query, lowerQuery, wordsOnly, matchCase) {
			return true
		}
	}
	return false
}

func identifierMatches(name string, query string, lowerQuery string, wordsOnly bool, matchCase bool) bool {
	if wordsOnly {
		if matchCase {
			return name == query
		}
		return strings.EqualFold(name, query)
	}
	if matchCase {
		return strings.Contains(name, query)
	}
	return strings.Contains(strings.ToLower(name), lowerQuery)
}
