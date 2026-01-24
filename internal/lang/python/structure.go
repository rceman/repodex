package python

import (
	"path/filepath"
	"strings"

	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/textutil"
)

// PythonStructureExtractor extracts class and function structure entries.
type PythonStructureExtractor struct{}

type openBlock struct {
	entryIndex int
	indent     int
	kind       string
}

// Structure scans a Python file and returns structure entries using indentation heuristics.
func (PythonStructureExtractor) Structure(path string, src []byte) ([]lang.StructureEntry, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".py" && ext != ".pyi" && ext != ".pyw" {
		return nil, nil
	}
	normalized := textutil.NormalizeNewlinesString(string(src))
	lines := strings.Split(normalized, "\n")
	if len(lines) == 0 {
		return nil, nil
	}

	entries := make([]lang.StructureEntry, 0, len(lines)/4)
	var blocks []openBlock
	lastCodeLine := 0

	for i := 0; i < len(lines); i++ {
		raw := lines[i]
		lineNum := i + 1
		trimmed := strings.TrimSpace(raw)
		indent := leadingIndent(raw)
		prevCodeLine := lastCodeLine
		isDecorator := strings.HasPrefix(trimmed, "@")
		isComment := strings.HasPrefix(trimmed, "#")
		if trimmed != "" && !isDecorator && !isComment {
			lastCodeLine = lineNum
			closeBlocks(&blocks, indent, lineNum, prevCodeLine, lines, &entries)
		}
		if trimmed == "" || isComment || isDecorator {
			continue
		}

		signature, returnType, headerEnd, kind, name := parseHeader(lines, i)
		if kind == "" || name == "" || signature == "" {
			continue
		}
		entryKind := kind
		if kind == "func" && isInsideClass(blocks, indent) {
			entryKind = "method"
		}
		entries = append(entries, lang.StructureEntry{
			StartLine:  lineNum,
			EndLine:    lineNum,
			Signature:  signature,
			ReturnType: returnType,
			Name:       name,
			Kind:       entryKind,
		})
		blocks = append(blocks, openBlock{entryIndex: len(entries) - 1, indent: indent, kind: entryKind})

		for j := i + 1; j <= headerEnd && j < len(lines); j++ {
			text := strings.TrimSpace(lines[j])
			if text != "" && !strings.HasPrefix(text, "@") && !strings.HasPrefix(text, "#") {
				lastCodeLine = j + 1
			}
		}
		i = headerEnd
	}

	if lastCodeLine == 0 {
		lastCodeLine = lastNonEmptyCodeLine(lines)
	}
	for len(blocks) > 0 {
		block := blocks[len(blocks)-1]
		blocks = blocks[:len(blocks)-1]
		endLine := lastCodeLine
		if endLine < entries[block.entryIndex].StartLine {
			endLine = entries[block.entryIndex].StartLine
		}
		entries[block.entryIndex].EndLine = endLine
	}
	return entries, nil
}

func closeBlocks(blocks *[]openBlock, indent int, lineNum int, prevContentLine int, lines []string, entries *[]lang.StructureEntry) {
	for len(*blocks) > 0 && indent <= (*blocks)[len(*blocks)-1].indent {
		block := (*blocks)[len(*blocks)-1]
		*blocks = (*blocks)[:len(*blocks)-1]
		candidateEnd := lineNum - 1
		endLine := prevContentLine
		if candidateEnd >= 1 {
			text := strings.TrimSpace(lines[candidateEnd-1])
			if text != "" && !strings.HasPrefix(text, "@") && !strings.HasPrefix(text, "#") {
				endLine = candidateEnd
			}
		}
		if endLine <= 0 {
			endLine = (*entries)[block.entryIndex].StartLine
		}
		(*entries)[block.entryIndex].EndLine = endLine
	}
}

func isInsideClass(blocks []openBlock, indent int) bool {
	for i := len(blocks) - 1; i >= 0; i-- {
		if blocks[i].kind == "class" && indent > blocks[i].indent {
			return true
		}
	}
	return false
}

func parseHeader(lines []string, start int) (string, string, int, string, string) {
	raw := strings.TrimSpace(lines[start])
	kind := ""
	name := ""

	fields := strings.Fields(raw)
	if len(fields) >= 1 && fields[0] == "class" {
		kind = "class"
		name = extractNameAfterKeyword(raw, "class")
	} else if len(fields) >= 2 && fields[0] == "async" && fields[1] == "def" {
		kind = "func"
		name = extractNameAfterKeyword(raw, "def")
	} else if len(fields) >= 1 && fields[0] == "def" {
		kind = "func"
		name = extractNameAfterKeyword(raw, "def")
	} else {
		return "", "", start, "", ""
	}

	parts := make([]string, 0, 2)
	parenDepth := 0
	inString := byte(0)
	escaped := false
	end := start
	for {
		line := strings.TrimSpace(lines[end])
		line = stripInlineComment(line)
		if line != "" {
			parts = append(parts, line)
		}
		parenDepth = updateParenDepth(line, parenDepth, &inString, &escaped)
		if parenDepth == 0 && headerEndsHere(line) {
			break
		}
		if end+1 >= len(lines) {
			break
		}
		end++
	}

	header := normalizeSignature(strings.Join(parts, " "))
	returnType := extractReturnType(header)
	signature := trimHeaderSuffix(header)
	if signature == "" {
		return "", "", end, "", ""
	}
	return signature, returnType, end, kind, name
}

func headerEndsHere(line string) bool {
	colon := strings.LastIndex(line, ":")
	if colon < 0 {
		return false
	}
	lastParen := strings.LastIndex(line, ")")
	if lastParen < 0 {
		return true
	}
	return colon > lastParen
}

func trimHeaderSuffix(signature string) string {
	term := headerTerminatorIndex(signature)
	if term < 0 {
		return signature
	}
	return strings.TrimSpace(signature[:term])
}

func normalizeSignature(signature string) string {
	signature = strings.ReplaceAll(signature, "\\", " ")
	return strings.Join(strings.Fields(signature), " ")
}

func extractReturnType(signature string) string {
	idx := strings.Index(signature, "->")
	if idx < 0 {
		return ""
	}
	start := idx + 2
	end := len(signature)
	if term := headerTerminatorIndex(signature); term >= 0 {
		end = term
	}
	if end <= start {
		return ""
	}
	return strings.Join(strings.Fields(strings.TrimSpace(signature[start:end])), " ")
}

func headerTerminatorIndex(signature string) int {
	colon := strings.LastIndex(signature, ":")
	if colon < 0 {
		return -1
	}
	lastParen := strings.LastIndex(signature, ")")
	if lastParen >= 0 && colon <= lastParen {
		return -1
	}
	return colon
}

func extractNameAfterKeyword(line string, keyword string) string {
	idx := strings.Index(line, keyword)
	if idx < 0 {
		return ""
	}
	rest := strings.TrimSpace(line[idx+len(keyword):])
	return extractIdentifier(rest)
}

func extractIdentifier(value string) string {
	if value == "" {
		return ""
	}
	start := -1
	for i, r := range value {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r == '_' {
			start = i
			break
		}
		if r != ' ' && r != '\t' {
			return ""
		}
	}
	if start == -1 {
		return ""
	}
	end := start
	for end < len(value) {
		r := value[end]
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			end++
			continue
		}
		break
	}
	return value[start:end]
}

func stripInlineComment(line string) string {
	inString := byte(0)
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inString != 0 {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == inString {
				inString = 0
			}
			continue
		}
		switch ch {
		case '"', '\'':
			inString = ch
		case '#':
			return strings.TrimSpace(line[:i])
		}
	}
	return line
}

func updateParenDepth(line string, depth int, inString *byte, escaped *bool) int {
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if *inString != 0 {
			if *escaped {
				*escaped = false
				continue
			}
			if ch == '\\' {
				*escaped = true
				continue
			}
			if ch == *inString {
				*inString = 0
			}
			continue
		}
		switch ch {
		case '#':
			return depth
		case '"', '\'':
			*inString = ch
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		}
	}
	return depth
}

func leadingIndent(line string) int {
	indent := 0
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case ' ':
			indent++
		case '\t':
			indent += 4
		default:
			return indent
		}
	}
	return indent
}

func lastNonEmptyCodeLine(lines []string) int {
	for i := len(lines) - 1; i >= 0; i-- {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "@") {
			continue
		}
		return i + 1
	}
	return 1
}
