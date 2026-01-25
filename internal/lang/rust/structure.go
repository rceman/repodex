package rust

import (
	"path/filepath"
	"strings"

	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/textutil"
)

// RustStructureExtractor extracts Rust structure entries using brace heuristics.
type RustStructureExtractor struct{}

type rustBlock struct {
	entryIndex int
	braceStart int
	lastCode   int
	inImpl     bool
}

type scanState struct {
	inBlockComment bool
	inString       bool
	inChar         bool
	inRawString    bool
	rawHashes      int
	escapeNext     bool
}

type pendingBlock struct {
	entryIndex int
	braceLine  int
	inImpl     bool
}

// Structure scans a Rust file and returns structure entries using brace heuristics.
func (RustStructureExtractor) Structure(path string, src []byte) ([]lang.StructureEntry, error) {
	if strings.ToLower(filepath.Ext(path)) != ".rs" {
		return nil, nil
	}
	normalized := textutil.NormalizeNewlinesString(string(src))
	lines := strings.Split(normalized, "\n")
	if len(lines) == 0 {
		return nil, nil
	}

	entries := make([]lang.StructureEntry, 0, len(lines)/4)
	var blocks []rustBlock
	state := scanState{}
	braceDepth := 0

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)
		attrLine := isAttributeLine(trimmed) || isDocCommentLine(trimmed)
		isCommentLine := strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*")

		var pending *pendingBlock
		if !attrLine && !isCommentLine && !state.inBlockComment && trimmed != "" {
			entry, headerEnd, braceLine, terminator := parseRustHeader(lines, i, isInImpl(blocks))
			if entry.Kind != "" {
				entry.StartLine = lineNum
				entry.EndLine = lineNum
				entries = append(entries, entry)
				if terminator == ';' {
					entries[len(entries)-1].EndLine = lineNum
				} else if braceLine >= 0 {
					pending = &pendingBlock{
						entryIndex: len(entries) - 1,
						braceLine:  braceLine,
						inImpl:     entry.Kind == "impl",
					}
				}
				for j := i; j <= headerEnd && j < len(lines); j++ {
					lineNum = j + 1
					trimmed := strings.TrimSpace(lines[j])
					attr := isAttributeLine(trimmed) || isDocCommentLine(trimmed)
					ignoreBraces := attr
					if isCodeLine(trimmed) {
						for idx := range blocks {
							blocks[idx].lastCode = lineNum
						}
						if pending != nil {
							entries[pending.entryIndex].EndLine = lineNum
						}
					}
					braceDelta := scanLineForBraces(lines[j], &state, ignoreBraces)
					braceDepth += braceDelta
					if pending != nil && pending.braceLine == j {
						if braceDelta > 0 {
							braceStart := braceDepth - (braceDelta - 1)
							blocks = append(blocks, rustBlock{
								entryIndex: pending.entryIndex,
								braceStart: braceStart,
								lastCode:   entries[pending.entryIndex].EndLine,
								inImpl:     pending.inImpl,
							})
						}
					}
					closeBlocksIfNeeded(&blocks, &entries, braceDepth)
				}
				i = headerEnd
				continue
			}
		}

		if isCodeLine(trimmed) {
			for idx := range blocks {
				blocks[idx].lastCode = lineNum
			}
		}
		ignoreBraces := attrLine
		braceDepth += scanLineForBraces(line, &state, ignoreBraces)
		closeBlocksIfNeeded(&blocks, &entries, braceDepth)
	}

	for len(blocks) > 0 {
		block := blocks[len(blocks)-1]
		blocks = blocks[:len(blocks)-1]
		endLine := block.lastCode
		if endLine <= 0 {
			endLine = entries[block.entryIndex].StartLine
		}
		entries[block.entryIndex].EndLine = endLine
	}
	return entries, nil
}

func parseRustHeader(lines []string, start int, inImpl bool) (lang.StructureEntry, int, int, byte) {
	raw := strings.TrimSpace(lines[start])
	if raw == "" {
		return lang.StructureEntry{}, start, -1, 0
	}

	kind, name := rustDeclKindName(raw)
	if kind == "" {
		return lang.StructureEntry{}, start, -1, 0
	}

	headerText, headerEnd, braceLine, terminator := collectHeader(lines, start)
	if headerText == "" {
		return lang.StructureEntry{}, start, -1, 0
	}
	signature := normalizeSignature(headerText)
	if signature == "" {
		return lang.StructureEntry{}, start, -1, 0
	}
	returnType := ""
	if kind == "func" || kind == "method" || kind == "impl" {
		returnType = parseReturnType(signature)
	}
	if kind == "impl" {
		name = extractImplName(signature)
	}
	if kind == "func" && inImpl {
		kind = "method"
	}
	return lang.StructureEntry{
		Name:       name,
		Kind:       kind,
		Signature:  signature,
		ReturnType: returnType,
	}, headerEnd, braceLine, terminator
}

func rustDeclKindName(raw string) (string, string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ""
	}
	rest := stripRustPrefixes(trimmed)
	if hasPrefixKeyword(rest, "struct") {
		return "struct", readIdent(rest[len("struct"):])
	}
	if hasPrefixKeyword(rest, "enum") {
		return "enum", readIdent(rest[len("enum"):])
	}
	if hasPrefixKeyword(rest, "trait") {
		return "trait", readIdent(rest[len("trait"):])
	}
	if hasPrefixKeyword(rest, "mod") {
		return "mod", readIdent(rest[len("mod"):])
	}
	if hasPrefixKeyword(rest, "impl") {
		return "impl", "impl"
	}
	if hasPrefixKeyword(rest, "fn") {
		return "func", readIdent(rest[len("fn"):])
	}
	return "", ""
}

func collectHeader(lines []string, start int) (string, int, int, byte) {
	state := scanState{}
	var parts []string
	braceLine := -1
	terminator := byte(0)
	headerEnd := start
	for i := start; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		pos, term, found := scanLineForTerminator(line, &state)
		if found {
			terminator = term
			headerEnd = i
			if term == '{' {
				braceLine = i
			}
			if pos > 0 {
				line = strings.TrimSpace(line[:pos])
			} else {
				line = ""
			}
			if line != "" {
				parts = append(parts, line)
			}
			break
		}
		parts = append(parts, line)
		headerEnd = i
	}
	if len(parts) == 0 {
		return "", headerEnd, -1, terminator
	}
	return strings.Join(parts, " "), headerEnd, braceLine, terminator
}

func scanLineForTerminator(line string, state *scanState) (int, byte, bool) {
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if state.inBlockComment {
			if ch == '*' && i+1 < len(line) && line[i+1] == '/' {
				state.inBlockComment = false
				i++
			}
			continue
		}
		if state.inRawString {
			if ch == '"' && rawStringTerminated(line[i:], state.rawHashes) {
				state.inRawString = false
				i += state.rawHashes
			}
			continue
		}
		if state.inString {
			if state.escapeNext {
				state.escapeNext = false
				continue
			}
			if ch == '\\' {
				state.escapeNext = true
				continue
			}
			if ch == '"' {
				state.inString = false
			}
			continue
		}
		if state.inChar {
			if state.escapeNext {
				state.escapeNext = false
				continue
			}
			if ch == '\\' {
				state.escapeNext = true
				continue
			}
			if ch == '\'' {
				state.inChar = false
			}
			continue
		}
		if ch == '/' && i+1 < len(line) && line[i+1] == '/' {
			return -1, 0, false
		}
		if ch == '/' && i+1 < len(line) && line[i+1] == '*' {
			state.inBlockComment = true
			i++
			continue
		}
		if ch == 'r' && startsRawString(line, i) {
			hashes, next := rawHashCount(line, i+1)
			if next < len(line) && line[next] == '"' {
				state.inRawString = true
				state.rawHashes = hashes
				i = next
				continue
			}
		}
		if ch == '"' {
			state.inString = true
			continue
		}
		if ch == '\'' {
			if isLifetimeStart(line, i) {
				continue
			}
			state.inChar = true
			continue
		}
		if ch == '{' || ch == ';' {
			return i, ch, true
		}
	}
	state.escapeNext = false
	return -1, 0, false
}

func scanLineForBraces(line string, state *scanState, ignoreBraces bool) int {
	braceDelta := 0
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if state.inBlockComment {
			if ch == '*' && i+1 < len(line) && line[i+1] == '/' {
				state.inBlockComment = false
				i++
			}
			continue
		}
		if state.inRawString {
			if ch == '"' && rawStringTerminated(line[i:], state.rawHashes) {
				state.inRawString = false
				i += state.rawHashes
			}
			continue
		}
		if state.inString {
			if state.escapeNext {
				state.escapeNext = false
				continue
			}
			if ch == '\\' {
				state.escapeNext = true
				continue
			}
			if ch == '"' {
				state.inString = false
			}
			continue
		}
		if state.inChar {
			if state.escapeNext {
				state.escapeNext = false
				continue
			}
			if ch == '\\' {
				state.escapeNext = true
				continue
			}
			if ch == '\'' {
				state.inChar = false
			}
			continue
		}
		if ch == '/' && i+1 < len(line) && line[i+1] == '/' {
			break
		}
		if ch == '/' && i+1 < len(line) && line[i+1] == '*' {
			state.inBlockComment = true
			i++
			continue
		}
		if ch == 'r' && startsRawString(line, i) {
			hashes, next := rawHashCount(line, i+1)
			if next < len(line) && line[next] == '"' {
				state.inRawString = true
				state.rawHashes = hashes
				i = next
				continue
			}
		}
		if ch == '"' {
			state.inString = true
			continue
		}
		if ch == '\'' {
			if isLifetimeStart(line, i) {
				continue
			}
			state.inChar = true
			continue
		}
		if ignoreBraces {
			continue
		}
		if ch == '{' {
			braceDelta++
		} else if ch == '}' {
			braceDelta--
		}
	}
	state.escapeNext = false
	return braceDelta
}

func closeBlocksIfNeeded(blocks *[]rustBlock, entries *[]lang.StructureEntry, braceDepth int) {
	for len(*blocks) > 0 {
		block := (*blocks)[len(*blocks)-1]
		if braceDepth >= block.braceStart {
			break
		}
		*blocks = (*blocks)[:len(*blocks)-1]
		endLine := block.lastCode
		if endLine <= 0 {
			endLine = (*entries)[block.entryIndex].StartLine
		}
		(*entries)[block.entryIndex].EndLine = endLine
	}
}

func isAttributeLine(trimmed string) bool {
	return strings.HasPrefix(trimmed, "#[")
}

func isDocCommentLine(trimmed string) bool {
	return strings.HasPrefix(trimmed, "///")
}

func isCodeLine(trimmed string) bool {
	if trimmed == "" {
		return false
	}
	if isAttributeLine(trimmed) || isDocCommentLine(trimmed) {
		return false
	}
	if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") {
		return false
	}
	trimmed = strings.TrimSpace(trimmed)
	if trimmed == "{" || trimmed == "}" || trimmed == "};" {
		return false
	}
	return true
}

func stripRustPrefixes(s string) string {
	rest := strings.TrimSpace(s)
	for {
		switch {
		case strings.HasPrefix(rest, "pub("):
			end := strings.Index(rest, ")")
			if end == -1 {
				return rest
			}
			rest = strings.TrimSpace(rest[end+1:])
		case strings.HasPrefix(rest, "pub "):
			rest = strings.TrimSpace(rest[len("pub "):])
		case strings.HasPrefix(rest, "async "):
			rest = strings.TrimSpace(rest[len("async "):])
		case strings.HasPrefix(rest, "unsafe "):
			rest = strings.TrimSpace(rest[len("unsafe "):])
		case strings.HasPrefix(rest, "extern "):
			rest = strings.TrimSpace(rest[len("extern "):])
			if strings.HasPrefix(rest, "\"") {
				if end := strings.Index(rest[1:], "\""); end >= 0 {
					rest = strings.TrimSpace(rest[end+2:])
				}
			}
		case strings.HasPrefix(rest, "const "):
			rest = strings.TrimSpace(rest[len("const "):])
		default:
			return rest
		}
	}
}

func hasPrefixKeyword(text string, keyword string) bool {
	if !strings.HasPrefix(text, keyword) {
		return false
	}
	if len(text) == len(keyword) {
		return true
	}
	next := text[len(keyword)]
	return next == ' ' || next == '(' || next == '<'
}

func readIdent(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range trimmed {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
			continue
		}
		break
	}
	return b.String()
}

func normalizeSignature(signature string) string {
	fields := strings.Fields(signature)
	return strings.Join(fields, " ")
}

func parseReturnType(signature string) string {
	arrow := strings.Index(signature, "->")
	if arrow == -1 {
		return ""
	}
	rest := strings.TrimSpace(signature[arrow+2:])
	if rest == "" {
		return ""
	}
	if idx := strings.Index(" "+rest, " where "); idx >= 0 {
		rest = strings.TrimSpace(rest[:idx])
	}
	return strings.TrimSpace(rest)
}

func extractImplName(signature string) string {
	rest := strings.TrimSpace(strings.TrimPrefix(signature, "impl"))
	if rest == "" {
		return "impl"
	}
	if idx := strings.Index(" "+rest, " where "); idx >= 0 {
		rest = strings.TrimSpace(rest[:idx])
	}
	if idx := strings.Index(rest, " for "); idx >= 0 {
		rest = strings.TrimSpace(rest[idx+5:])
	}
	if rest == "" {
		return "impl"
	}
	return "impl " + rest
}

func startsRawString(line string, idx int) bool {
	if idx >= len(line) {
		return false
	}
	if line[idx] != 'r' {
		return false
	}
	if idx+1 >= len(line) {
		return false
	}
	next := line[idx+1]
	return next == '"' || next == '#'
}

func rawHashCount(line string, idx int) (int, int) {
	count := 0
	for idx < len(line) && line[idx] == '#' {
		count++
		idx++
	}
	return count, idx
}

func rawStringTerminated(remaining string, hashes int) bool {
	if !strings.HasPrefix(remaining, "\"") {
		return false
	}
	remaining = remaining[1:]
	if hashes == 0 {
		return true
	}
	if len(remaining) < hashes {
		return false
	}
	for i := 0; i < hashes; i++ {
		if remaining[i] != '#' {
			return false
		}
	}
	return true
}

func isInImpl(blocks []rustBlock) bool {
	for i := len(blocks) - 1; i >= 0; i-- {
		if blocks[i].inImpl {
			return true
		}
	}
	return false
}

func isLifetimeStart(line string, idx int) bool {
	if idx+1 >= len(line) {
		return false
	}
	next := line[idx+1]
	if !isIdentStart(next) {
		return false
	}
	for j := idx + 2; j < len(line); j++ {
		ch := line[j]
		if ch == '\'' {
			return false
		}
		if ch == ' ' || ch == '\t' || ch == ',' || ch == ')' || ch == ';' || ch == '{' || ch == '}' || ch == '>' {
			break
		}
	}
	return true
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}
