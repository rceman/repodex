package golang

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"strings"
	"unicode/utf8"

	"github.com/memkit/repodex/internal/lang"
)

const maxSignatureRunes = 200

// GoStructureExtractor extracts top-level type, function, and method entries.
type GoStructureExtractor struct{}

// Structure parses a Go file and returns structure entries for top-level declarations.
func (GoStructureExtractor) Structure(path string, src []byte) ([]lang.StructureEntry, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}

	entries := make([]lang.StructureEntry, 0, len(file.Decls))
	for _, decl := range file.Decls {
		switch node := decl.(type) {
		case *ast.FuncDecl:
			entry, ok := funcEntry(fset, node)
			if ok {
				entries = append(entries, entry)
			}
		case *ast.GenDecl:
			if node.Tok != token.TYPE {
				continue
			}
			for _, spec := range node.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				entry, ok := typeEntry(fset, typeSpec)
				if ok {
					entries = append(entries, entry)
				}
			}
		}
	}
	return entries, nil
}

func funcEntry(fset *token.FileSet, decl *ast.FuncDecl) (lang.StructureEntry, bool) {
	startLine := fset.Position(decl.Pos()).Line
	if startLine <= 0 {
		return lang.StructureEntry{}, false
	}

	endLine := fset.Position(decl.End()).Line
	if decl.Body != nil {
		endLine = fset.Position(decl.Body.Rbrace).Line
	}
	if endLine <= 0 || endLine < startLine {
		return lang.StructureEntry{}, false
	}

	sig, ok := renderFuncSignature(fset, decl)
	if !ok {
		return lang.StructureEntry{}, false
	}

	kind := "func"
	if decl.Recv != nil && len(decl.Recv.List) > 0 {
		kind = "method"
	}
	return lang.StructureEntry{
		StartLine: startLine,
		EndLine:   endLine,
		Signature: normalizeSignature(sig),
		Name:      decl.Name.Name,
		Kind:      kind,
	}, true
}

func typeEntry(fset *token.FileSet, spec *ast.TypeSpec) (lang.StructureEntry, bool) {
	startLine := fset.Position(spec.Pos()).Line
	endLine := fset.Position(spec.End()).Line
	if startLine <= 0 || endLine <= 0 || endLine < startLine {
		return lang.StructureEntry{}, false
	}

	sig, ok := renderTypeSignature(fset, spec)
	if !ok {
		return lang.StructureEntry{}, false
	}

	return lang.StructureEntry{
		StartLine: startLine,
		EndLine:   endLine,
		Signature: normalizeSignature(sig),
		Name:      spec.Name.Name,
		Kind:      "type",
	}, true
}

func renderFuncSignature(fset *token.FileSet, decl *ast.FuncDecl) (string, bool) {
	recv := ""
	if decl.Recv != nil && len(decl.Recv.List) > 0 {
		recvText, ok := renderReceiver(fset, decl.Recv)
		if !ok {
			return "", false
		}
		recvText = strings.TrimSpace(recvText)
		if recvText != "" {
			recv = recvText + " "
		}
	}
	body := bodySuffix(decl.Body != nil)
	base := fmt.Sprintf("func %s%s(", recv, decl.Name.Name)
	results := renderResults(fset, decl.Type.Results)
	params := renderParamTokens(fset, decl.Type.Params)

	full := base + strings.Join(params, ", ") + ")"
	if results != "" {
		full += " " + results
	}
	full += body
	full = normalizeSignature(full)
	if fitsSignature(full) {
		return full, true
	}

	if results != "" {
		shortWithResults := base + buildParamsWithBudget(params, lenInRunes(base), lenInRunes(") "+results+body)) + ") " + results + body
		shortWithResults = normalizeSignature(shortWithResults)
		if fitsSignature(shortWithResults) {
			return shortWithResults, true
		}
	}

	short := base + buildParamsWithBudget(params, lenInRunes(base), lenInRunes(")"+body)) + ")" + body
	return normalizeSignature(short), true
}

func renderTypeSignature(fset *token.FileSet, spec *ast.TypeSpec) (string, bool) {
	name := spec.Name.Name
	switch node := spec.Type.(type) {
	case *ast.StructType:
		return renderStructSignature(fset, name, node), true
	case *ast.InterfaceType:
		return renderInterfaceSignature(fset, name, node), true
	default:
		return renderSimpleTypeSignature(fset, name, spec.Assign != 0, spec.Type)
	}
}

func renderStructSignature(fset *token.FileSet, name string, node *ast.StructType) string {
	fields := make([]string, 0, len(node.Fields.List))
	for _, field := range node.Fields.List {
		if len(field.Names) == 0 {
			fieldType, ok := renderNode(fset, field.Type)
			if !ok {
				continue
			}
			fields = append(fields, fieldType)
			continue
		}
		names := make([]string, 0, len(field.Names))
		for _, n := range field.Names {
			names = append(names, n.Name)
		}
		fieldType, ok := renderNode(fset, field.Type)
		if !ok {
			continue
		}
		fields = append(fields, strings.Join(names, ", ")+" "+fieldType)
	}
	return buildTypeBody("type "+name+" struct { ", fields)
}

func renderInterfaceSignature(fset *token.FileSet, name string, node *ast.InterfaceType) string {
	methods := make([]string, 0, len(node.Methods.List))
	for _, field := range node.Methods.List {
		if len(field.Names) == 0 {
			entry, ok := renderNode(fset, field.Type)
			if !ok {
				continue
			}
			methods = append(methods, entry)
			continue
		}
		for _, n := range field.Names {
			entry, ok := renderInterfaceMethod(fset, n.Name, field.Type)
			if !ok {
				continue
			}
			methods = append(methods, entry)
		}
	}
	return buildTypeBody("type "+name+" interface { ", methods)
}

func renderInterfaceMethod(fset *token.FileSet, name string, node ast.Expr) (string, bool) {
	if fn, ok := node.(*ast.FuncType); ok {
		funcType, ok := renderFuncType(fset, fn)
		if !ok {
			return "", false
		}
		return name + funcType, true
	}
	text, ok := renderNode(fset, node)
	if !ok {
		return "", false
	}
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "func ") {
		text = strings.TrimPrefix(text, "func ")
	} else if strings.HasPrefix(text, "func") {
		text = strings.TrimPrefix(text, "func")
	}
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "(") {
		return name + text, true
	}
	return name + " " + text, true
}

func renderSimpleTypeSignature(fset *token.FileSet, name string, isAlias bool, node ast.Expr) (string, bool) {
	text, ok := renderNode(fset, node)
	if !ok {
		return "", false
	}
	if isAlias {
		return fmt.Sprintf("type %s = %s", name, text), true
	}
	return fmt.Sprintf("type %s %s", name, text), true
}

func renderFuncType(fset *token.FileSet, node *ast.FuncType) (string, bool) {
	text, ok := renderNode(fset, node)
	if !ok {
		return "", false
	}
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "func")
	text = strings.TrimSpace(text)
	return text, true
}

func renderResults(fset *token.FileSet, results *ast.FieldList) string {
	if results == nil || len(results.List) == 0 {
		return ""
	}
	items := make([]string, 0, len(results.List))
	for _, field := range results.List {
		fieldType, ok := renderNode(fset, field.Type)
		if !ok {
			continue
		}
		fieldType = strings.TrimSpace(fieldType)
		if len(field.Names) == 0 {
			items = append(items, fieldType)
			continue
		}
		names := make([]string, 0, len(field.Names))
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
		items = append(items, strings.Join(names, ", ")+" "+fieldType)
	}
	if len(items) == 0 {
		return ""
	}
	if len(items) == 1 && len(results.List) == 1 && len(results.List[0].Names) == 0 {
		return items[0]
	}
	return "(" + strings.Join(items, ", ") + ")"
}

func renderParamTokens(fset *token.FileSet, params *ast.FieldList) []string {
	if params == nil || len(params.List) == 0 {
		return nil
	}
	tokens := make([]string, 0, len(params.List))
	for _, field := range params.List {
		fieldType, ok := renderNode(fset, field.Type)
		if !ok {
			continue
		}
		fieldType = strings.TrimSpace(fieldType)
		if len(field.Names) == 0 {
			tokens = append(tokens, fieldType)
			continue
		}
		names := make([]string, 0, len(field.Names))
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
		tokens = append(tokens, strings.Join(names, ", ")+" "+fieldType)
	}
	return tokens
}

func renderReceiver(fset *token.FileSet, recv *ast.FieldList) (string, bool) {
	if recv == nil || len(recv.List) == 0 {
		return "", true
	}
	fields := make([]string, 0, len(recv.List))
	for _, field := range recv.List {
		fieldType, ok := renderNode(fset, field.Type)
		if !ok {
			return "", false
		}
		if len(field.Names) == 0 {
			fields = append(fields, fieldType)
			continue
		}
		names := make([]string, 0, len(field.Names))
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
		fields = append(fields, strings.Join(names, ", ")+" "+fieldType)
	}
	return "(" + strings.Join(fields, ", ") + ")", true
}

func buildTypeBody(prefix string, items []string) string {
	result := prefix + "… }"
	current := make([]string, 0, len(items))
	for _, item := range items {
		next := append(current, item)
		candidate := prefix + strings.Join(next, "; ") + "; … }"
		if fitsSignature(candidate) {
			current = next
			result = candidate
			continue
		}
		break
	}
	return result
}

func buildParamsWithBudget(params []string, baseLen, suffixLen int) string {
	if len(params) == 0 {
		return ""
	}
	used := make([]string, 0, len(params))
	currentLen := baseLen
	for i, param := range params {
		sepLen := 0
		if i > 0 {
			sepLen = lenInRunes(", ")
		}
		paramLen := lenInRunes(param)
		if currentLen+sepLen+paramLen+suffixLen <= maxSignatureRunes {
			used = append(used, param)
			currentLen += sepLen + paramLen
			continue
		}
		break
	}
	if len(used) == len(params) {
		return strings.Join(used, ", ")
	}
	if len(used) > 0 {
		if currentLen+lenInRunes(", …")+suffixLen <= maxSignatureRunes {
			return strings.Join(used, ", ") + ", …"
		}
	}
	return "…"
}

func bodySuffix(hasBody bool) string {
	if hasBody {
		return " { … }"
	}
	return ""
}

func renderNode(fset *token.FileSet, node ast.Node) (string, bool) {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, node); err != nil {
		return "", false
	}
	return buf.String(), true
}

func normalizeSignature(raw string) string {
	var b strings.Builder
	space := false
	for _, r := range raw {
		switch r {
		case '\r', '\n', '\t', ' ':
			if !space {
				b.WriteByte(' ')
				space = true
			}
		default:
			b.WriteRune(r)
			space = false
		}
	}
	out := strings.TrimSpace(b.String())
	return out
}

func fitsSignature(sig string) bool {
	return utf8.RuneCountInString(sig) <= maxSignatureRunes
}

func lenInRunes(s string) int {
	return utf8.RuneCountInString(s)
}
