package ts

import (
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/textutil"
)

// TSStructureExtractor extracts structure entries from TypeScript/TSX files.
type TSStructureExtractor struct{}

type tsImportEntry struct {
	start   int
	end     int
	leaf    string
	symbols []string
}

type tsLocalEntry struct {
	start     int
	end       int
	signature string
}

type tsFromEntry struct {
	start int
	end   int
	names []string
}

type tsFromGroup struct {
	source  string
	entries []tsFromEntry
}

type tsPendingStmt struct {
	kind  string
	start int
	parts []string
	depth int
}

type tsStatementScanResult struct {
	code       string
	depthDelta int
}

type tsBlock struct {
	entryIndex int
	startDepth int
	started    bool
	kind       string
}

func (TSStructureExtractor) Structure(path string, src []byte) ([]lang.StructureEntry, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".ts" && ext != ".tsx" && ext != ".mts" && ext != ".cts" {
		return nil, nil
	}
	normalized := textutil.NormalizeNewlinesString(string(src))
	lines := strings.Split(normalized, "\n")
	entries := make([]lang.StructureEntry, 0, len(lines)/2)
	importGroups := make(map[string][]tsImportEntry)
	constEntries := make([]tsLocalEntry, 0)
	letEntries := make([]tsLocalEntry, 0)
	reactEntries := make([]tsLocalEntry, 0)
	funcEntries := make([]tsLocalEntry, 0)

	inBlockComment := false
	var pending *tsPendingStmt

	for i := 1; i <= len(lines); i++ {
		raw := lines[i-1]
		result := scanTSStatementLine(raw, &inBlockComment)
		code := strings.TrimSpace(result.code)
		if pending != nil {
			pending.parts = append(pending.parts, code)
			pending.depth = applyDepthDelta(pending.depth, result.depthDelta)
			if statementComplete(code, pending.depth) {
				stmt := joinStatementParts(pending.parts)
				switch pending.kind {
				case "import":
					if prefix, entry, ok := parseTSImportStatement(stmt, pending.start, i); ok {
						importGroups[prefix] = append(importGroups[prefix], entry)
					}
				case "const":
					handleTSConst(stmt, pending.start, i, &constEntries, &funcEntries)
				case "let":
					handleTSLet(stmt, pending.start, i, &letEntries)
				case "react":
					if entry, ok := parseTSReactive(stmt, pending.start, i); ok {
						reactEntries = append(reactEntries, entry)
					}
				case "func":
					if entry, ok := parseTSFunction(stmt, pending.start, i); ok {
						funcEntries = append(funcEntries, entry)
					}
				}
				pending = nil
			}
			continue
		}
		if code == "" || isTSCommentLine(code) {
			continue
		}
		if strings.HasPrefix(code, "import ") {
			pending = &tsPendingStmt{
				kind:  "import",
				start: i,
				parts: []string{code},
				depth: applyDepthDelta(0, result.depthDelta),
			}
			if statementComplete(code, pending.depth) {
				stmt := joinStatementParts(pending.parts)
				if prefix, entry, ok := parseTSImportStatement(stmt, pending.start, i); ok {
					importGroups[prefix] = append(importGroups[prefix], entry)
				}
				pending = nil
			}
			continue
		}
		if strings.HasPrefix(code, "$:") {
			pending = &tsPendingStmt{
				kind:  "react",
				start: i,
				parts: []string{code},
				depth: applyDepthDelta(0, result.depthDelta),
			}
			if statementComplete(code, pending.depth) {
				stmt := joinStatementParts(pending.parts)
				if entry, ok := parseTSReactive(stmt, pending.start, i); ok {
					reactEntries = append(reactEntries, entry)
				}
				pending = nil
			}
			continue
		}
		if strings.HasPrefix(code, "const ") || strings.HasPrefix(code, "export const ") {
			pending = &tsPendingStmt{
				kind:  "const",
				start: i,
				parts: []string{code},
				depth: applyDepthDelta(0, result.depthDelta),
			}
			if statementComplete(code, pending.depth) {
				stmt := joinStatementParts(pending.parts)
				handleTSConst(stmt, pending.start, i, &constEntries, &funcEntries)
				pending = nil
			}
			continue
		}
		if strings.HasPrefix(code, "let ") || strings.HasPrefix(code, "export let ") {
			pending = &tsPendingStmt{
				kind:  "let",
				start: i,
				parts: []string{code},
				depth: applyDepthDelta(0, result.depthDelta),
			}
			if statementComplete(code, pending.depth) {
				stmt := joinStatementParts(pending.parts)
				handleTSLet(stmt, pending.start, i, &letEntries)
				pending = nil
			}
			continue
		}
		if strings.HasPrefix(code, "function ") || strings.HasPrefix(code, "async function ") ||
			strings.HasPrefix(code, "export function ") || strings.HasPrefix(code, "export async function ") {
			pending = &tsPendingStmt{
				kind:  "func",
				start: i,
				parts: []string{code},
				depth: applyDepthDelta(0, result.depthDelta),
			}
			if statementComplete(code, pending.depth) {
				stmt := joinStatementParts(pending.parts)
				if entry, ok := parseTSFunction(stmt, pending.start, i); ok {
					funcEntries = append(funcEntries, entry)
				}
				pending = nil
			}
			continue
		}
	}

	appendGroupEntries := func(label string, groupEntries []tsLocalEntry) {
		if len(groupEntries) == 0 {
			return
		}
		entries = append(entries, lang.StructureEntry{Kind: "group", Signature: label})
		for _, entry := range groupEntries {
			entries = append(entries, lang.StructureEntry{
				StartLine: entry.start,
				EndLine:   entry.end,
				Signature: entry.signature,
			})
		}
	}

	isSvelteScript := strings.Contains(path, ".svelte.") || strings.HasSuffix(path, ".svelte")
	if len(importGroups) > 0 {
		type importGroup struct {
			prefix string
			items  []tsImportEntry
			start  int
		}
		groups := make([]importGroup, 0, len(importGroups))
		for prefix, entries := range importGroups {
			merged := mergeImportEntries(entries)
			minStart := 0
			for _, entry := range merged {
				if entry.start == 0 {
					continue
				}
				if minStart == 0 || entry.start < minStart {
					minStart = entry.start
				}
			}
			groups = append(groups, importGroup{
				prefix: prefix,
				items:  merged,
				start:  minStart,
			})
		}
		sort.Slice(groups, func(i, j int) bool {
			if groups[i].start != groups[j].start {
				if groups[i].start == 0 {
					return false
				}
				if groups[j].start == 0 {
					return true
				}
				return groups[i].start < groups[j].start
			}
			return groups[i].prefix < groups[j].prefix
		})
		for _, groupInfo := range groups {
			prefix := groupInfo.prefix
			group := groupInfo.items
			if len(group) == 0 {
				continue
			}
			sort.Slice(group, func(i, j int) bool {
				if group[i].start != group[j].start {
					return group[i].start < group[j].start
				}
				if group[i].end != group[j].end {
					return group[i].end < group[j].end
				}
				if group[i].leaf != group[j].leaf {
					return group[i].leaf < group[j].leaf
				}
				return strings.Join(group[i].symbols, ",") < strings.Join(group[j].symbols, ",")
			})
			inlineExternal := isExternalImportPrefix(prefix) && len(group) == 1
			if isSvelteScript && prefix == "svelte" {
				inlineExternal = false
			}
			if inlineExternal {
				signature := buildImportEntrySignature(group[0])
				if signature == "" {
					signature = prefix
				} else {
					signature = prefix + " " + signature
				}
				entries = append(entries, lang.StructureEntry{Kind: "group", Signature: "import " + signature})
				continue
			}
			groupHeader := "import " + prefix
			if isSvelteScript && prefix == "svelte" {
				groupHeader = "import"
			}
			entries = append(entries, lang.StructureEntry{Kind: "group", Signature: groupHeader})
			for _, entry := range group {
				signature := buildImportEntrySignature(entry)
				if signature == "" {
					continue
				}
				entries = append(entries, lang.StructureEntry{
					StartLine: entry.start,
					EndLine:   entry.end,
					Signature: signature,
				})
			}
		}
	}

	appendGroupEntries("const", constEntries)
	appendGroupEntries("let", letEntries)
	appendGroupEntries("react", reactEntries)
	appendGroupEntries("func", funcEntries)

	return entries, nil
}

func mergeImportEntries(group []tsImportEntry) []tsImportEntry {
	if len(group) < 2 {
		return group
	}
	merged := make(map[string]tsImportEntry, len(group))
	for _, entry := range group {
		key := entry.leaf
		current, ok := merged[key]
		if !ok {
			current = entry
		} else {
			if entry.start < current.start {
				current.start = entry.start
			}
			if entry.end > current.end {
				current.end = entry.end
			}
			current.symbols = append(current.symbols, entry.symbols...)
		}
		merged[key] = current
	}
	out := make([]tsImportEntry, 0, len(merged))
	for _, entry := range merged {
		entry.symbols = dedupeSymbols(entry.symbols)
		sort.Strings(entry.symbols)
		out = append(out, entry)
	}
	return out
}

func scanTSStatementLine(raw string, inBlockComment *bool) tsStatementScanResult {
	var builder strings.Builder
	depthDelta := 0
	inSingle := false
	inDouble := false
	inBacktick := false
	for i := 0; i < len(raw); {
		if *inBlockComment {
			if strings.HasPrefix(raw[i:], "*/") {
				*inBlockComment = false
				i += 2
				continue
			}
			i++
			continue
		}
		if !inSingle && !inDouble && !inBacktick {
			if strings.HasPrefix(raw[i:], "/*") {
				*inBlockComment = true
				i += 2
				continue
			}
			if strings.HasPrefix(raw[i:], "//") {
				break
			}
		}
		ch := raw[i]
		if ch == '\\' && (inSingle || inDouble || inBacktick) {
			if i+1 < len(raw) {
				builder.WriteByte(ch)
				builder.WriteByte(raw[i+1])
				i += 2
				continue
			}
		}
		switch ch {
		case '\'':
			if !inDouble && !inBacktick {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle && !inBacktick {
				inDouble = !inDouble
			}
		case '`':
			if !inSingle && !inDouble {
				inBacktick = !inBacktick
			}
		case '(', '[', '{':
			if !inSingle && !inDouble && !inBacktick {
				depthDelta++
			}
		case ')', ']', '}':
			if !inSingle && !inDouble && !inBacktick {
				depthDelta--
			}
		}
		builder.WriteByte(ch)
		i++
	}
	return tsStatementScanResult{code: builder.String(), depthDelta: depthDelta}
}

func applyDepthDelta(depth int, delta int) int {
	depth += delta
	if depth < 0 {
		return 0
	}
	return depth
}

func statementComplete(code string, depth int) bool {
	if depth > 0 {
		return false
	}
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return false
	}
	if strings.HasSuffix(trimmed, "=>") {
		return false
	}
	if strings.HasSuffix(trimmed, "=") || strings.HasSuffix(trimmed, ",") || strings.HasSuffix(trimmed, ".") {
		return false
	}
	return true
}

func joinStatementParts(parts []string) string {
	var builder strings.Builder
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if builder.Len() > 0 {
			builder.WriteByte(' ')
		}
		builder.WriteString(part)
	}
	return squeezeSpacesOutsideQuotes(builder.String())
}

func squeezeSpacesOutsideQuotes(value string) string {
	var builder strings.Builder
	inSingle := false
	inDouble := false
	inBacktick := false
	lastSpace := false
	for _, r := range value {
		switch r {
		case '\'':
			if !inDouble && !inBacktick {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle && !inBacktick {
				inDouble = !inDouble
			}
		case '`':
			if !inSingle && !inDouble {
				inBacktick = !inBacktick
			}
		}
		if !inSingle && !inDouble && !inBacktick && unicode.IsSpace(r) {
			if lastSpace {
				continue
			}
			builder.WriteRune(' ')
			lastSpace = true
			continue
		}
		lastSpace = false
		builder.WriteRune(r)
	}
	return strings.TrimSpace(builder.String())
}

func parseTSImportStatement(stmt string, start int, end int) (string, tsImportEntry, bool) {
	normalized := strings.TrimSpace(stmt)
	normalized = strings.TrimSuffix(normalized, ";")
	normalized = squeezeSpacesOutsideQuotes(normalized)
	if strings.HasPrefix(normalized, "import type ") {
		normalized = "import " + strings.TrimSpace(strings.TrimPrefix(normalized, "import type "))
	}
	if !strings.HasPrefix(normalized, "import ") {
		return "", tsImportEntry{}, false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(normalized, "import "))
	if strings.HasPrefix(rest, "\"") || strings.HasPrefix(rest, "'") || strings.HasPrefix(rest, "`") {
		return "", tsImportEntry{}, false
	}
	clause, source, ok := splitImportClause(rest)
	if !ok {
		return "", tsImportEntry{}, false
	}
	symbols := parseImportSymbols(clause)
	prefix, leaf := importPrefixLeaf(source)
	if prefix == "" {
		return "", tsImportEntry{}, false
	}
	return prefix, tsImportEntry{
		start:   start,
		end:     end,
		leaf:    leaf,
		symbols: symbols,
	}, true
}

func splitImportClause(rest string) (string, string, bool) {
	inSingle := false
	inDouble := false
	inBacktick := false
	for i := 0; i+6 <= len(rest); i++ {
		ch := rest[i]
		switch ch {
		case '\'':
			if !inDouble && !inBacktick {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle && !inBacktick {
				inDouble = !inDouble
			}
		case '`':
			if !inSingle && !inDouble {
				inBacktick = !inBacktick
			}
		}
		if inSingle || inDouble || inBacktick {
			continue
		}
		if strings.HasPrefix(rest[i:], " from ") {
			clause := strings.TrimSpace(rest[:i])
			sourcePart := strings.TrimSpace(rest[i+6:])
			source, ok := readImportSource(sourcePart)
			if !ok {
				return "", "", false
			}
			return clause, source, true
		}
	}
	return "", "", false
}

func readImportSource(sourcePart string) (string, bool) {
	sourcePart = strings.TrimSpace(sourcePart)
	if sourcePart == "" {
		return "", false
	}
	quote := sourcePart[0]
	if quote != '"' && quote != '\'' && quote != '`' {
		return "", false
	}
	endIdx := strings.IndexByte(sourcePart[1:], quote)
	if endIdx == -1 {
		return "", false
	}
	return sourcePart[1 : endIdx+1], true
}

func importPrefixLeaf(source string) (string, string) {
	trimmed := strings.TrimSpace(source)
	if trimmed == "" {
		return "", ""
	}
	for strings.HasSuffix(trimmed, "/") && trimmed != "/" {
		trimmed = strings.TrimSuffix(trimmed, "/")
	}
	if idx := strings.Index(trimmed, "?"); idx != -1 {
		trimmed = trimmed[:idx]
	}
	if idx := strings.Index(trimmed, "#"); idx != -1 {
		trimmed = trimmed[:idx]
	}
	lower := strings.ToLower(trimmed)
	for _, ext := range []string{".svelte", ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"} {
		if strings.HasSuffix(lower, ext) {
			trimmed = trimmed[:len(trimmed)-len(ext)]
			break
		}
	}
	if strings.HasPrefix(trimmed, "@") && strings.Count(trimmed, "/") == 1 {
		return trimmed, ""
	}
	slash := strings.LastIndex(trimmed, "/")
	if slash == -1 {
		return trimmed, ""
	}
	prefix := trimmed[:slash]
	if prefix == "." {
		prefix = "./"
	} else if prefix == ".." {
		prefix = "../"
	}
	return prefix, trimmed[slash+1:]
}

func parseImportSymbols(clause string) []string {
	clause = strings.TrimSpace(clause)
	if clause == "" {
		return nil
	}
	var symbols []string
	braceStart := strings.Index(clause, "{")
	braceEnd := strings.LastIndex(clause, "}")
	prefix := clause
	if braceStart != -1 && braceEnd > braceStart {
		prefix = strings.TrimSpace(clause[:braceStart])
		named := clause[braceStart+1 : braceEnd]
		symbols = append(symbols, parseNamedImports(named)...)
	}
	if prefix != "" {
		prefix = strings.TrimSuffix(prefix, ",")
		prefix = strings.TrimSpace(prefix)
		if strings.HasPrefix(prefix, "*") {
			if alias := parseNamespaceImport(prefix); alias != "" {
				symbols = append(symbols, alias)
			}
		} else if prefix != "" {
			symbols = append(symbols, prefix)
		}
	}
	symbols = dedupeSymbols(symbols)
	sort.Strings(symbols)
	return symbols
}

func buildImportEntrySignature(entry tsImportEntry) string {
	signature := entry.leaf
	symbols := entry.symbols
	if signature != "" && len(symbols) > 0 {
		filtered := symbols[:0]
		for _, symbol := range symbols {
			if symbol == signature {
				continue
			}
			filtered = append(filtered, symbol)
		}
		symbols = filtered
	}
	if len(symbols) > 0 {
		joined := strings.Join(symbols, ",")
		if signature == "" {
			signature = joined
		} else {
			signature = signature + " " + joined
		}
	}
	return signature
}

func isExternalImportPrefix(prefix string) bool {
	return !strings.HasPrefix(prefix, ".") && !strings.HasPrefix(prefix, "$lib")
}

func parseNamedImports(named string) []string {
	parts := strings.Split(named, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		part = strings.TrimPrefix(part, "type ")
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, " as ") {
			chunks := strings.SplitN(part, " as ", 2)
			orig := strings.TrimSpace(chunks[0])
			alias := strings.TrimSpace(chunks[1])
			if orig != "" && alias != "" {
				if orig == alias {
					out = append(out, orig)
				} else {
					out = append(out, orig+" "+alias)
				}
			} else if orig != "" {
				out = append(out, orig)
			}
			continue
		}
		out = append(out, part)
	}
	return out
}

func parseNamespaceImport(value string) string {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "*") {
		return ""
	}
	value = strings.TrimPrefix(value, "*")
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "as ") {
		value = strings.TrimSpace(strings.TrimPrefix(value, "as "))
	}
	return strings.TrimSpace(value)
}

func dedupeSymbols(symbols []string) []string {
	if len(symbols) < 2 {
		return symbols
	}
	seen := make(map[string]struct{}, len(symbols))
	out := make([]string, 0, len(symbols))
	for _, symbol := range symbols {
		if _, ok := seen[symbol]; ok {
			continue
		}
		seen[symbol] = struct{}{}
		out = append(out, symbol)
	}
	return out
}

func handleTSConst(stmt string, start int, end int, constEntries *[]tsLocalEntry, funcEntries *[]tsLocalEntry) {
	rest := strings.TrimSpace(stmt)
	exported := false
	if strings.HasPrefix(rest, "export ") {
		exported = true
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "export "))
	}
	if !strings.HasPrefix(rest, "const ") {
		return
	}
	rest = strings.TrimSpace(strings.TrimPrefix(rest, "const "))
	name, nIdx := readTSIdentifierToken(rest)
	if name == "" {
		return
	}
	afterName := strings.TrimSpace(rest[nIdx:])
	eqIdx := strings.Index(afterName, "=")
	if eqIdx == -1 {
		return
	}
	expr := strings.TrimSpace(afterName[eqIdx+1:])
	if arrowIdx := findArrowIndex(expr); arrowIdx != -1 {
		if entry, ok := parseTSArrowFunc(name, expr, start, end); ok {
			if exported {
				entry.signature = "export " + entry.signature
			}
			*funcEntries = append(*funcEntries, entry)
			return
		}
	}
	if callee := parseCallCallee(expr); callee != "" {
		*constEntries = append(*constEntries, tsLocalEntry{
			start:     start,
			end:       end,
			signature: name + " returns " + callee,
		})
		return
	}
	if value := inferTSValue(expr); value != "" {
		*constEntries = append(*constEntries, tsLocalEntry{
			start:     start,
			end:       end,
			signature: name + " " + value,
		})
	}
}

func handleTSLet(stmt string, start int, end int, letEntries *[]tsLocalEntry) {
	rest := strings.TrimSpace(stmt)
	if strings.HasPrefix(rest, "export ") {
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "export "))
	}
	if !strings.HasPrefix(rest, "let ") {
		return
	}
	rest = strings.TrimSpace(strings.TrimPrefix(rest, "let "))
	name, nIdx := readTSIdentifierToken(rest)
	if name == "" {
		return
	}
	afterName := strings.TrimSpace(rest[nIdx:])
	colonIdx := strings.Index(afterName, ":")
	eqIdx := strings.Index(afterName, "=")
	if colonIdx != -1 && (eqIdx == -1 || colonIdx < eqIdx) {
		typeValue := strings.TrimSpace(afterName[colonIdx+1:])
		if eqIdx != -1 {
			typeValue = strings.TrimSpace(afterName[colonIdx+1 : eqIdx])
		}
		typeValue = normalizeTypeValue(typeValue)
		if typeValue != "" {
			*letEntries = append(*letEntries, tsLocalEntry{
				start:     start,
				end:       end,
				signature: name + " " + typeValue,
			})
			return
		}
	}
	if eqIdx != -1 {
		expr := strings.TrimSpace(afterName[eqIdx+1:])
		if value := inferTSValue(expr); value != "" {
			*letEntries = append(*letEntries, tsLocalEntry{
				start:     start,
				end:       end,
				signature: name + " " + value,
			})
			return
		}
	}
}

func parseTSReactive(stmt string, start int, end int) (tsLocalEntry, bool) {
	rest := strings.TrimSpace(strings.TrimPrefix(stmt, "$:"))
	if strings.HasPrefix(rest, "{") {
		return tsLocalEntry{}, false
	}
	eqIdx := strings.Index(rest, "=")
	if eqIdx == -1 {
		return tsLocalEntry{}, false
	}
	left := strings.TrimSpace(rest[:eqIdx])
	name, _ := readTSIdentifierToken(left)
	if name == "" {
		return tsLocalEntry{}, false
	}
	value := inferTSValue(strings.TrimSpace(rest[eqIdx+1:]))
	if value == "" {
		return tsLocalEntry{}, false
	}
	return tsLocalEntry{
		start:     start,
		end:       end,
		signature: name + " " + value,
	}, true
}

func parseTSFunction(stmt string, start int, end int) (tsLocalEntry, bool) {
	rest := strings.TrimSpace(stmt)
	exported := false
	if strings.HasPrefix(rest, "export ") {
		exported = true
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "export "))
	}
	if strings.HasPrefix(rest, "async ") {
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "async "))
	}
	if !strings.HasPrefix(rest, "function ") {
		return tsLocalEntry{}, false
	}
	rest = strings.TrimSpace(strings.TrimPrefix(rest, "function "))
	name, idx := readTSIdentifierToken(rest)
	if name == "" {
		return tsLocalEntry{}, false
	}
	params := parseTSParamList(rest[idx:])
	signature := name
	if exported {
		signature = "export " + signature
	}
	if params != "" {
		signature = signature + " " + params
	}
	return tsLocalEntry{start: start, end: end, signature: signature}, true
}

func parseTSArrowFunc(name string, expr string, start int, end int) (tsLocalEntry, bool) {
	arrowIdx := findArrowIndex(expr)
	if arrowIdx == -1 {
		return tsLocalEntry{}, false
	}
	left := strings.TrimSpace(expr[:arrowIdx])
	if strings.HasPrefix(left, "async ") {
		left = strings.TrimSpace(strings.TrimPrefix(left, "async "))
	}
	params := ""
	if strings.HasPrefix(left, "(") && strings.Contains(left, ")") {
		closeIdx := strings.LastIndex(left, ")")
		if closeIdx > 0 {
			params = left[1:closeIdx]
		}
	} else {
		params = strings.TrimSpace(left)
	}
	params = normalizeParamList(params)
	signature := name
	if params != "" {
		signature = signature + " " + params
	}
	return tsLocalEntry{start: start, end: end, signature: signature}, true
}

func parseTSParamList(raw string) string {
	openIdx := strings.Index(raw, "(")
	closeIdx := strings.Index(raw, ")")
	if openIdx == -1 || closeIdx == -1 || closeIdx <= openIdx {
		return ""
	}
	return normalizeParamList(raw[openIdx+1 : closeIdx])
}

func normalizeParamList(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parts := splitParamParts(value)
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if idx := strings.Index(part, "="); idx != -1 {
			part = strings.TrimSpace(part[:idx])
		}
		if idx := strings.Index(part, ":"); idx != -1 {
			name := strings.TrimSpace(part[:idx])
			typ := normalizeTypeValue(part[idx+1:])
			if name != "" && typ != "" {
				out = append(out, name+":"+typ)
				continue
			}
			if name != "" {
				out = append(out, name)
			}
			continue
		}
		out = append(out, part)
	}
	return strings.Join(out, " ")
}

func splitParamParts(value string) []string {
	var parts []string
	var builder strings.Builder
	depth := 0
	for _, r := range value {
		switch r {
		case '<', '(', '[', '{':
			depth++
		case '>', ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, builder.String())
				builder.Reset()
				continue
			}
		}
		builder.WriteRune(r)
	}
	parts = append(parts, builder.String())
	return parts
}

func parseTSDestructure(value string) (string, []string, bool) {
	closeIdx := strings.Index(value, "}")
	if closeIdx == -1 {
		return "", nil, false
	}
	namesPart := value[1:closeIdx]
	rest := strings.TrimSpace(value[closeIdx+1:])
	eqIdx := strings.Index(rest, "=")
	if eqIdx == -1 {
		return "", nil, false
	}
	source := strings.TrimSpace(rest[eqIdx+1:])
	if idx := strings.Index(source, ";"); idx != -1 {
		source = strings.TrimSpace(source[:idx])
	}
	if !isSimpleIdentifier(source) {
		return "", nil, false
	}
	names := parseDestructureNames(namesPart)
	if len(names) == 0 {
		return "", nil, false
	}
	return source, names, true
}

func parseDestructureNames(value string) []string {
	items := strings.Split(value, ",")
	out := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		item = strings.TrimPrefix(item, "...")
		if item == "" {
			continue
		}
		if idx := strings.Index(item, "="); idx != -1 {
			item = strings.TrimSpace(item[:idx])
		}
		if idx := strings.Index(item, ":"); idx != -1 {
			orig := strings.TrimSpace(item[:idx])
			alias := strings.TrimSpace(item[idx+1:])
			if alias != "" {
				if cut := strings.Index(alias, "="); cut != -1 {
					alias = strings.TrimSpace(alias[:cut])
				}
			}
			if orig != "" && alias != "" {
				out = append(out, orig+" "+alias)
				continue
			}
			if orig != "" {
				out = append(out, orig)
			}
			continue
		}
		out = append(out, item)
	}
	return out
}

func appendFromGroup(groups *[]tsFromGroup, index map[string]int, source string, entry tsFromEntry) {
	if source == "" {
		return
	}
	pos, ok := index[source]
	if !ok {
		*groups = append(*groups, tsFromGroup{source: source})
		pos = len(*groups) - 1
		index[source] = pos
	}
	(*groups)[pos].entries = append((*groups)[pos].entries, entry)
}

func parseCallCallee(expr string) string {
	expr = strings.TrimSpace(expr)
	if strings.HasPrefix(expr, "await ") {
		expr = strings.TrimSpace(strings.TrimPrefix(expr, "await "))
	}
	if strings.HasPrefix(expr, "new ") {
		expr = strings.TrimSpace(strings.TrimPrefix(expr, "new "))
	}
	openIdx := strings.Index(expr, "(")
	if openIdx <= 0 {
		return ""
	}
	callee := strings.TrimSpace(expr[:openIdx])
	if callee == "" {
		return ""
	}
	if token := readTSDottedToken(callee); token != callee {
		return ""
	}
	return callee
}

func inferTSValue(expr string) string {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return ""
	}
	if strings.HasPrefix(expr, "await ") {
		expr = strings.TrimSpace(strings.TrimPrefix(expr, "await "))
	}
	if strings.HasPrefix(expr, "\"") || strings.HasPrefix(expr, "'") {
		if lit := readStringLiteral(expr); lit != "" {
			if lit == "\"\"" || lit == "''" {
				return "string"
			}
			return lit
		}
	}
	if expr == "true" || expr == "false" {
		return expr
	}
	if token := readTSDottedToken(expr); token != "" {
		return token
	}
	return headToken(expr)
}

func readStringLiteral(value string) string {
	if value == "" {
		return ""
	}
	quote := value[0]
	if quote != '"' && quote != '\'' {
		return ""
	}
	i := 1
	for i < len(value) {
		if value[i] == '\\' && i+1 < len(value) {
			i += 2
			continue
		}
		if value[i] == quote {
			return value[:i+1]
		}
		i++
	}
	return ""
}

func headToken(value string) string {
	for i := 0; i < len(value); i++ {
		if isTSIdentStart(value[i]) {
			return readTSDottedToken(value[i:])
		}
	}
	return ""
}

func readTSDottedToken(value string) string {
	name, idx := readTSIdentifierToken(value)
	if name == "" {
		return ""
	}
	for idx < len(value) {
		if value[idx] != '.' {
			break
		}
		next, nIdx := readTSIdentifierToken(value[idx+1:])
		if next == "" {
			break
		}
		name = name + "." + next
		idx += nIdx + 1
	}
	return name
}

func readTSIdentifierToken(raw string) (string, int) {
	var builder strings.Builder
	idx := 0
	for idx < len(raw) {
		r := rune(raw[idx])
		if idx == 0 {
			if !isTSIdentStart(raw[idx]) {
				break
			}
		} else if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '$') {
			break
		}
		builder.WriteByte(raw[idx])
		idx++
	}
	return builder.String(), idx
}

func isTSIdentStart(b byte) bool {
	return unicode.IsLetter(rune(b)) || b == '_' || b == '$'
}

func isSimpleIdentifier(value string) bool {
	name, idx := readTSIdentifierToken(value)
	return name != "" && idx == len(value)
}

func currentClassDepth(classBlocks []tsBlock, depth int) bool {
	if len(classBlocks) == 0 {
		return false
	}
	return depth > classBlocks[len(classBlocks)-1].startDepth
}

type tsScanResult struct {
	code       string
	openBraces int
}

func scanTSLine(raw string, braceDepth *int, inBlockComment *bool) tsScanResult {
	var builder strings.Builder
	openBraces := 0
	for i := 0; i < len(raw); {
		if *inBlockComment {
			if strings.HasPrefix(raw[i:], "*/") {
				*inBlockComment = false
				i += 2
				continue
			}
			i++
			continue
		}
		if strings.HasPrefix(raw[i:], "/*") {
			*inBlockComment = true
			i += 2
			continue
		}
		if strings.HasPrefix(raw[i:], "//") {
			break
		}
		switch raw[i] {
		case '"', '\'', '`':
			quote := raw[i]
			builder.WriteByte(' ')
			i++
			for i < len(raw) {
				if raw[i] == '\\' && i+1 < len(raw) {
					i += 2
					continue
				}
				if raw[i] == quote {
					i++
					break
				}
				i++
			}
			continue
		case '{':
			openBraces++
			*braceDepth++
		case '}':
			if *braceDepth > 0 {
				*braceDepth--
			}
		}
		builder.WriteByte(raw[i])
		i++
	}
	return tsScanResult{code: builder.String(), openBraces: openBraces}
}

func isTSCommentLine(trimmed string) bool {
	switch {
	case strings.HasPrefix(trimmed, "//"):
		return true
	case strings.HasPrefix(trimmed, "/*"):
		return true
	case strings.HasPrefix(trimmed, "*"):
		return true
	default:
		return false
	}
}

func parseTSClassEntry(line string, lineNum int) (lang.StructureEntry, bool, bool) {
	if !strings.HasPrefix(line, "class ") {
		return lang.StructureEntry{}, false, false
	}
	name := strings.TrimSpace(strings.TrimPrefix(line, "class "))
	className, _ := readTSIdentifier(name)
	if className == "" {
		return lang.StructureEntry{}, false, false
	}
	signature := normalizeSignature(line)
	return lang.StructureEntry{
		StartLine: lineNum,
		Signature: signature,
		Name:      className,
		Kind:      "class",
	}, true, strings.Contains(line, "{")
}

func parseTSFuncEntry(line string, lineNum int) (lang.StructureEntry, bool, bool) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(line, "export "))
	if strings.HasPrefix(trimmed, "function ") {
		name := strings.TrimSpace(strings.TrimPrefix(trimmed, "function "))
		funcName, _ := readTSIdentifier(name)
		if funcName == "" {
			return lang.StructureEntry{}, false, false
		}
		signature := normalizeScriptSignature(trimmed)
		signature = normalizeTypeAnnotations(signature)
		ret := extractReturnType(signature)
		return lang.StructureEntry{
			StartLine:  lineNum,
			Signature:  signature,
			ReturnType: ret,
			Name:       funcName,
			Kind:       "func",
		}, true, strings.Contains(trimmed, "{")
	}
	if strings.HasPrefix(trimmed, "const ") || strings.HasPrefix(trimmed, "let ") || strings.HasPrefix(trimmed, "var ") {
		entry, ok, openBlock := parseTSArrowFuncEntry(trimmed, lineNum)
		if ok {
			return entry, true, openBlock
		}
	}
	return lang.StructureEntry{}, false, false
}

func parseTSArrowFuncEntry(line string, lineNum int) (lang.StructureEntry, bool, bool) {
	rest := strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(rest, "const "):
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "const "))
	case strings.HasPrefix(rest, "let "):
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "let "))
	case strings.HasPrefix(rest, "var "):
		rest = strings.TrimSpace(strings.TrimPrefix(rest, "var "))
	}
	name, _ := readTSIdentifier(rest)
	if name == "" {
		return lang.StructureEntry{}, false, false
	}
	eqIdx := strings.Index(rest, "=")
	if eqIdx == -1 {
		return lang.StructureEntry{}, false, false
	}
	rhs := strings.TrimSpace(rest[eqIdx+1:])
	asyncPrefix := false
	if strings.HasPrefix(rhs, "async ") {
		asyncPrefix = true
		rhs = strings.TrimSpace(rhs[len("async "):])
	}
	arrowIdx := findArrowIndex(rhs)
	if arrowIdx == -1 {
		return lang.StructureEntry{}, false, false
	}
	preArrow := strings.TrimSpace(rhs[:arrowIdx])
	signature := "func " + name
	if asyncPrefix {
		signature += " async"
	}
	if preArrow != "" {
		signature += " " + preArrow
	}
	signature = normalizeScriptSignature(signature)
	signature = normalizeTypeAnnotations(signature)
	ret := extractReturnType(signature)
	openBlock := strings.Contains(rhs[arrowIdx+2:], "{")
	return lang.StructureEntry{
		StartLine:  lineNum,
		Signature:  signature,
		ReturnType: ret,
		Name:       name,
		Kind:       "func",
	}, true, openBlock
}

func parseTSMethodEntry(line string, lineNum int) (lang.StructureEntry, bool, bool) {
	if strings.HasPrefix(line, "if ") || strings.HasPrefix(line, "for ") || strings.HasPrefix(line, "while ") || strings.HasPrefix(line, "switch ") {
		return lang.StructureEntry{}, false, false
	}
	if strings.HasPrefix(line, "function ") {
		return lang.StructureEntry{}, false, false
	}
	if strings.Contains(line, "=>") {
		return lang.StructureEntry{}, false, false
	}
	rest := stripTSModifiers(line)
	name, consumed := readTSIdentifier(rest)
	if name == "" {
		return lang.StructureEntry{}, false, false
	}
	rest = strings.TrimSpace(rest[consumed:])
	if !strings.HasPrefix(rest, "(") {
		return lang.StructureEntry{}, false, false
	}
	signature := "method " + name + rest
	signature = normalizeSignature(signature)
	signature = normalizeTypeAnnotations(signature)
	ret := extractReturnType(signature)
	return lang.StructureEntry{
		StartLine:  lineNum,
		Signature:  signature,
		ReturnType: ret,
		Name:       name,
		Kind:       "method",
	}, true, strings.Contains(line, "{")
}

func stripTSModifiers(line string) string {
	rest := strings.TrimSpace(line)
	for {
		parts := strings.Fields(rest)
		if len(parts) == 0 {
			return rest
		}
		switch parts[0] {
		case "public", "private", "protected", "static", "async", "get", "set", "readonly", "override", "abstract", "declare":
			rest = strings.TrimSpace(rest[len(parts[0]):])
			continue
		}
		return rest
	}
}

func readTSIdentifier(raw string) (string, int) {
	var builder strings.Builder
	idx := 0
	for idx < len(raw) {
		r := rune(raw[idx])
		if idx == 0 {
			if !(unicode.IsLetter(r) || r == '_') {
				break
			}
		} else if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			break
		}
		builder.WriteByte(raw[idx])
		idx++
	}
	return builder.String(), idx
}

func normalizeSignature(signature string) string {
	signature = strings.TrimSpace(signature)
	signature = strings.TrimSuffix(signature, "{")
	signature = strings.TrimSuffix(signature, ";")
	signature = strings.TrimSpace(signature)
	signature = strings.Join(strings.Fields(signature), " ")
	signature = strings.ReplaceAll(signature, ", ", ",")
	signature = strings.ReplaceAll(signature, ") :", "):")
	return signature
}

func normalizeScriptSignature(signature string) string {
	signature = normalizeSignature(signature)
	signature = strings.ReplaceAll(signature, "function ", "func ")
	signature = strings.ReplaceAll(signature, "async func ", "func async ")
	signature = strings.ReplaceAll(signature, ": ", ":")
	signature = strings.ReplaceAll(signature, " :", ":")
	return signature
}

func normalizeTypeAnnotations(signature string) string {
	var builder strings.Builder
	inSingle := false
	inDouble := false
	for i := 0; i < len(signature); i++ {
		ch := signature[i]
		switch ch {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		}
		if ch != ':' || inSingle || inDouble {
			builder.WriteByte(ch)
			continue
		}
		builder.WriteByte(':')
		i++
		for i < len(signature) && unicode.IsSpace(rune(signature[i])) {
			i++
		}
		segment, end := readTypeSegment(signature, i)
		segment = normalizeTypeValue(segment)
		builder.WriteString(segment)
		i = end - 1
	}
	return builder.String()
}

func readTypeSegment(signature string, start int) (string, int) {
	inSingle := false
	inDouble := false
	angleDepth := 0
	parenDepth := 0
	bracketDepth := 0
	i := start
	for i < len(signature) {
		ch := signature[i]
		switch ch {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		}
		if !inSingle && !inDouble {
			switch ch {
			case '<':
				angleDepth++
			case '>':
				if angleDepth > 0 {
					angleDepth--
				}
			case '(':
				parenDepth++
			case ')':
				if parenDepth > 0 {
					parenDepth--
				} else if angleDepth == 0 && bracketDepth == 0 {
					return strings.TrimSpace(signature[start:i]), i
				}
			case '[':
				bracketDepth++
			case ']':
				if bracketDepth > 0 {
					bracketDepth--
				}
			case ',':
				if angleDepth == 0 && parenDepth == 0 && bracketDepth == 0 {
					return strings.TrimSpace(signature[start:i]), i
				}
			case '{', ';':
				if angleDepth == 0 && parenDepth == 0 && bracketDepth == 0 {
					return strings.TrimSpace(signature[start:i]), i
				}
			case '=':
				if angleDepth == 0 && parenDepth == 0 && bracketDepth == 0 {
					if i+1 < len(signature) && signature[i+1] == '>' {
						return strings.TrimSpace(signature[start:i]), i
					}
				}
			}
		}
		i++
	}
	return strings.TrimSpace(signature[start:]), len(signature)
}

func normalizeTypeValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parts, seps := splitTypeParts(value)
	for i, part := range parts {
		parts[i] = stripSpacesOutsideQuotes(strings.TrimSpace(part))
	}
	var builder strings.Builder
	for i, part := range parts {
		if part == "" {
			continue
		}
		if builder.Len() > 0 {
			sep := '|'
			if i-1 < len(seps) {
				sep = seps[i-1]
			}
			builder.WriteRune(sep)
		}
		builder.WriteString(part)
	}
	return builder.String()
}

func splitTypeParts(value string) ([]string, []rune) {
	var parts []string
	var seps []rune
	var builder strings.Builder
	inSingle := false
	inDouble := false
	for _, r := range value {
		switch r {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		}
		if !inSingle && !inDouble && (r == '|' || r == '&') {
			parts = append(parts, builder.String())
			builder.Reset()
			seps = append(seps, r)
			continue
		}
		builder.WriteRune(r)
	}
	parts = append(parts, builder.String())
	return parts, seps
}

func stripSpacesOutsideQuotes(value string) string {
	var builder strings.Builder
	inSingle := false
	inDouble := false
	for _, r := range value {
		switch r {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		}
		if !inSingle && !inDouble && unicode.IsSpace(r) {
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

func extractReturnType(signature string) string {
	closeIdx := strings.Index(signature, ")")
	if closeIdx == -1 {
		return ""
	}
	rest := strings.TrimSpace(signature[closeIdx+1:])
	if !strings.HasPrefix(rest, ":") {
		return ""
	}
	rest = strings.TrimSpace(rest[1:])
	rest = strings.TrimSuffix(rest, "{")
	rest = strings.TrimSpace(rest)
	return rest
}

func findArrowIndex(value string) int {
	inSingle := false
	inDouble := false
	parenDepth := 0
	bracketDepth := 0
	for i := 0; i < len(value)-1; i++ {
		ch := value[i]
		switch ch {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		}
		if !inSingle && !inDouble {
			switch ch {
			case '(':
				parenDepth++
			case ')':
				if parenDepth > 0 {
					parenDepth--
				}
			case '[':
				bracketDepth++
			case ']':
				if bracketDepth > 0 {
					bracketDepth--
				}
			}
			if parenDepth == 0 && bracketDepth == 0 && ch == '=' && value[i+1] == '>' {
				return i
			}
		}
	}
	return -1
}
