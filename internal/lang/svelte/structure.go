package svelte

import (
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/textutil"
)

// SvelteStructureExtractor extracts script, HTML, and CSS structure entries from .svelte files.
type SvelteStructureExtractor struct{}

type tagBlock struct {
	startLine   int
	openEndLine int
	endLine     int
	lang        string
}

type scriptScanResult struct {
	code       string
	openBraces int
}

type openBlock struct {
	entryIndex int
	startDepth int
	started    bool
}

type htmlTagOpen struct {
	name        string
	startLine   int
	openEndLine int
	entryIndex  int
}

var (
	htmlAttrRe = regexp.MustCompile(`([A-Za-z][A-Za-z0-9_:-]*)\s*=\s*(\{[^}]*\}|"[^"]*"|'[^']*')`)
	htmlOnRe   = regexp.MustCompile(`\bon(?:(?::([A-Za-z0-9_-]+)(?:\|[A-Za-z0-9_-]+)*)|([A-Za-z0-9_-]+))\s*(?:=\s*(\{[^}]*\}|"[^"]*"|'[^']*'))?`)
	htmlIDRe   = regexp.MustCompile(`\bid\s*=\s*(\{[^}]*\}|"[^"]*"|'[^']*')`)
	htmlClass  = regexp.MustCompile(`\bclass\s*=\s*(\{[^}]*\}|"[^"]*"|'[^']*')`)
	htmlClose  = regexp.MustCompile(`</\s*([A-Za-z][A-Za-z0-9:_-]*)\s*>`)
	handlerRe  = regexp.MustCompile(`([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*)\s*\(`)
)

var identRe = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*`)

// Structure scans a Svelte file and returns structure entries using heuristics.
func (SvelteStructureExtractor) Structure(path string, src []byte) ([]lang.StructureEntry, error) {
	if !strings.EqualFold(filepath.Ext(path), ".svelte") {
		return nil, nil
	}
	normalized := textutil.NormalizeNewlinesString(string(src))
	lines := strings.Split(normalized, "\n")
	scriptBlocks, styleBlocks := scanBlocks(lines)

	opts := getOptions()
	entries := make([]lang.StructureEntry, 0, len(lines)/2)
	scriptEntries := make([]lang.StructureEntry, 0, len(lines)/4)
	htmlEntries := make([]lang.StructureEntry, 0, len(lines)/4)
	cssEntries := make([]lang.StructureEntry, 0, len(lines)/8)
	for _, block := range scriptBlocks {
		scriptEntries = append(scriptEntries, parseScriptBlock(lines, block)...)
	}
	htmlEntries = append(htmlEntries, parseHTMLEntries(lines, scriptBlocks, styleBlocks, opts)...)
	cssEntries = append(cssEntries, parseCSSEntries(lines, styleBlocks)...)

	if !opts.showGroups {
		entries = append(entries, scriptEntries...)
		entries = append(entries, htmlEntries...)
		entries = append(entries, cssEntries...)
		return entries, nil
	}

	if len(scriptEntries) > 0 {
		entries = append(entries, groupEntry("SCRIPT"))
		entries = append(entries, scriptEntries...)
	}
	if len(htmlEntries) > 0 {
		entries = append(entries, groupEntry("HTML"))
		entries = append(entries, htmlEntries...)
	}
	if len(cssEntries) > 0 {
		entries = append(entries, groupEntry("CSS"))
		entries = append(entries, cssEntries...)
	}
	return entries, nil
}

func groupEntry(name string) lang.StructureEntry {
	return lang.StructureEntry{
		Signature: name,
		Kind:      "group",
		Name:      name,
	}
}

func scanBlocks(lines []string) ([]tagBlock, []tagBlock) {
	var scripts []tagBlock
	var styles []tagBlock
	inComment := false
	var current *tagBlock
	var currentClose string

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if inComment {
			if strings.Contains(line, "-->") {
				inComment = false
			}
			continue
		}
		if idx := strings.Index(line, "<!--"); idx != -1 {
			if strings.Index(line[idx+4:], "-->") == -1 {
				inComment = true
			}
			continue
		}
		if current != nil {
			if strings.Contains(line, currentClose) {
				current.endLine = i + 1
				if currentClose == "</script" {
					scripts = append(scripts, *current)
				} else {
					styles = append(styles, *current)
				}
				current = nil
				currentClose = ""
			}
			continue
		}
		if idx := strings.Index(line, "<script"); idx != -1 {
			openEnd, tagText := scanOpenTag(lines, i, idx)
			lang := extractAttrValue(tagText, "lang")
			current = &tagBlock{
				startLine:   i + 1,
				openEndLine: openEnd + 1,
				lang:        lang,
			}
			currentClose = "</script"
			continue
		}
		if idx := strings.Index(line, "<style"); idx != -1 {
			openEnd, tagText := scanOpenTag(lines, i, idx)
			lang := extractAttrValue(tagText, "lang")
			current = &tagBlock{
				startLine:   i + 1,
				openEndLine: openEnd + 1,
				lang:        lang,
			}
			currentClose = "</style"
		}
	}
	if current != nil {
		current.endLine = len(lines)
		if currentClose == "</script" {
			scripts = append(scripts, *current)
		} else {
			styles = append(styles, *current)
		}
	}
	return scripts, styles
}

func scanOpenTag(lines []string, startLine int, startIdx int) (int, string) {
	var builder strings.Builder
	inSingle := false
	inDouble := false
	braceDepth := 0
	line := startLine
	col := startIdx

	for line < len(lines) {
		row := lines[line]
		for col < len(row) {
			ch := row[col]
			builder.WriteByte(ch)
			switch ch {
			case '\'':
				if !inDouble {
					inSingle = !inSingle
				}
			case '"':
				if !inSingle {
					inDouble = !inDouble
				}
			case '{':
				if !inSingle && !inDouble {
					braceDepth++
				}
			case '}':
				if !inSingle && !inDouble && braceDepth > 0 {
					braceDepth--
				}
			case '>':
				if !inSingle && !inDouble && braceDepth == 0 {
					return line, builder.String()
				}
			}
			col++
		}
		builder.WriteByte(' ')
		line++
		col = 0
	}
	return len(lines) - 1, builder.String()
}

func parseScriptBlock(lines []string, block tagBlock) []lang.StructureEntry {
	contentStart := block.openEndLine + 1
	contentEnd := block.endLine - 1
	if contentStart < 1 {
		contentStart = 1
	}
	if contentEnd > len(lines) {
		contentEnd = len(lines)
	}
	if contentEnd < contentStart {
		return nil
	}
	isTS := strings.EqualFold(strings.TrimSpace(block.lang), "ts")
	entries := make([]lang.StructureEntry, 0, 8)
	var blocks []openBlock
	braceDepth := 0
	inBlockComment := false

	for i := contentStart; i <= contentEnd; i++ {
		raw := lines[i-1]
		prevDepth := braceDepth
		result := scanScriptLine(raw, &braceDepth, &inBlockComment)
		trimmed := strings.TrimSpace(result.code)
		propLine := strings.TrimSpace(stripInlineComment(raw))
		if trimmed == "" || isScriptCommentLine(trimmed) {
			continue
		}
		if entry, ok := parsePropEntry(propLine, i); ok {
			entries = append(entries, entry)
			continue
		}
		if entry, ok, needsBlock := parseFuncEntry(trimmed, i, isTS); ok {
			if !needsBlock {
				entry.EndLine = i
			}
			entries = append(entries, entry)
			if needsBlock {
				blocks = append(blocks, openBlock{
					entryIndex: len(entries) - 1,
					startDepth: prevDepth,
					started:    result.openBraces > 0,
				})
			}
		}
		if len(blocks) > 0 {
			for j := len(blocks) - 1; j >= 0; j-- {
				if !blocks[j].started && braceDepth > blocks[j].startDepth {
					blocks[j].started = true
					break
				}
			}
		}
		for len(blocks) > 0 {
			top := blocks[len(blocks)-1]
			if !top.started || braceDepth > top.startDepth {
				break
			}
			if entries[top.entryIndex].EndLine == 0 {
				entries[top.entryIndex].EndLine = i
			}
			blocks = blocks[:len(blocks)-1]
		}
	}
	lastLine := contentEnd
	for _, blk := range blocks {
		if entries[blk.entryIndex].EndLine == 0 {
			entries[blk.entryIndex].EndLine = lastLine
		}
	}
	return entries
}

func scanScriptLine(raw string, braceDepth *int, inBlockComment *bool) scriptScanResult {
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
	return scriptScanResult{code: builder.String(), openBraces: openBraces}
}

func stripInlineComment(raw string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle {
			inDouble = !inDouble
		}
		if !inSingle && !inDouble && ch == '/' && i+1 < len(raw) {
			if raw[i+1] == '/' {
				return raw[:i]
			}
		}
	}
	return raw
}

func isScriptCommentLine(trimmed string) bool {
	switch {
	case strings.HasPrefix(trimmed, "//"):
		return true
	case strings.HasPrefix(trimmed, "/*"):
		return true
	case strings.HasPrefix(trimmed, "*"):
		return true
	case strings.HasPrefix(trimmed, "*/"):
		return true
	default:
		return false
	}
}

func parsePropEntry(line string, lineNum int) (lang.StructureEntry, bool) {
	if !strings.HasPrefix(line, "export let ") {
		return lang.StructureEntry{}, false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(line, "export let "))
	name, consumed := readIdentifier(rest)
	if name == "" {
		return lang.StructureEntry{}, false
	}
	rest = strings.TrimSpace(rest[consumed:])
	typePart := ""
	if strings.HasPrefix(rest, ":") {
		rest = strings.TrimSpace(rest[1:])
		typePart = readType(rest)
		typePart = normalizePropType(typePart)
	}
	signature := "prop " + name
	if typePart != "" {
		signature += ":" + typePart
	}
	signature = normalizePropSignature(signature)
	return lang.StructureEntry{
		StartLine: lineNum,
		EndLine:   lineNum,
		Signature: signature,
		Name:      name,
		Kind:      "prop",
	}, true
}

func parseFuncEntry(line string, lineNum int, isTS bool) (lang.StructureEntry, bool, bool) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(line, "export "))
	if strings.HasPrefix(trimmed, "function ") {
		name := strings.TrimSpace(strings.TrimPrefix(trimmed, "function "))
		name = strings.TrimLeftFunc(name, func(r rune) bool { return unicode.IsSpace(r) })
		funcName, _ := readIdentifier(name)
		if funcName == "" {
			return lang.StructureEntry{}, false, false
		}
		signature := normalizeScriptSignature(trimmed)
		signature = normalizeTypeAnnotations(signature)
		ret := ""
		if isTS {
			ret = extractReturnType(signature)
		}
		return lang.StructureEntry{
			StartLine:  lineNum,
			Signature:  signature,
			ReturnType: ret,
			Name:       funcName,
			Kind:       "func",
		}, true, strings.Contains(trimmed, "{")
	}
	if strings.HasPrefix(trimmed, "const ") {
		entry, ok, openBlock := parseArrowFuncEntry(trimmed, lineNum, isTS)
		if ok {
			return entry, true, openBlock
		}
	}
	return lang.StructureEntry{}, false, false
}

func parseArrowFuncEntry(line string, lineNum int, isTS bool) (lang.StructureEntry, bool, bool) {
	rest := strings.TrimSpace(strings.TrimPrefix(line, "const "))
	name, _ := readIdentifier(rest)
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
	ret := ""
	if isTS {
		ret = extractReturnType(signature)
	}
	openBlock := strings.Contains(rhs[arrowIdx+2:], "{")
	return lang.StructureEntry{
		StartLine:  lineNum,
		Signature:  signature,
		ReturnType: ret,
		Name:       name,
		Kind:       "func",
	}, true, openBlock
}

func readIdentifier(raw string) (string, int) {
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

func readType(raw string) string {
	end := len(raw)
	for i, r := range raw {
		if r == '=' || r == ';' || r == ',' {
			end = i
			break
		}
	}
	return strings.TrimSpace(raw[:end])
}

func normalizeSignature(signature string) string {
	signature = strings.TrimSpace(signature)
	signature = strings.TrimSuffix(signature, "{")
	signature = strings.TrimSuffix(signature, ";")
	signature = strings.TrimSpace(signature)
	return strings.Join(strings.Fields(signature), " ")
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
		segment = normalizePropType(segment)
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

func normalizePropSignature(signature string) string {
	signature = strings.TrimSpace(signature)
	signature = strings.ReplaceAll(signature, ": ", ":")
	signature = strings.ReplaceAll(signature, " :", ":")
	return signature
}

func normalizePropType(value string) string {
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

func extractArrowReturnType(signature string) string {
	closeIdx := strings.Index(signature, ")")
	if closeIdx == -1 {
		return ""
	}
	rest := strings.TrimSpace(signature[closeIdx+1:])
	if !strings.HasPrefix(rest, ":") {
		return ""
	}
	rest = strings.TrimSpace(rest[1:])
	if idx := strings.Index(rest, "=>"); idx != -1 {
		rest = rest[:idx]
	}
	rest = strings.TrimSpace(rest)
	return rest
}

func parseHTMLEntries(lines []string, scripts []tagBlock, styles []tagBlock, opts svelteOptions) []lang.StructureEntry {
	var entries []lang.StructureEntry
	var tagStack []htmlTagOpen
	inComment := false

	for i := 0; i < len(lines); i++ {
		lineNum := i + 1
		if lineInBlocks(lineNum, scripts) || lineInBlocks(lineNum, styles) {
			continue
		}
		line := lines[i]
		if inComment {
			if strings.Contains(line, "-->") {
				inComment = false
			}
			continue
		}
		if idx := strings.Index(line, "<!--"); idx != -1 {
			if strings.Index(line[idx+4:], "-->") == -1 {
				inComment = true
			}
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "{#each") {
			entry := parseControlStart(trimmed, lineNum, "each")
			if entry != nil {
				entries = append(entries, *entry)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "{#if") {
			entry := parseControlStart(trimmed, lineNum, "if")
			if entry != nil {
				entries = append(entries, *entry)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "{#await") {
			entry := parseControlStart(trimmed, lineNum, "await")
			if entry != nil {
				entries = append(entries, *entry)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "{#key") {
			entry := parseControlStart(trimmed, lineNum, "key")
			if entry != nil {
				entries = append(entries, *entry)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "{/each") {
			closeControlEntry(entries, "each", lineNum)
			continue
		}
		if strings.HasPrefix(trimmed, "{/if") {
			closeControlEntry(entries, "if", lineNum)
			continue
		}
		if strings.HasPrefix(trimmed, "{/await") {
			closeControlEntry(entries, "await", lineNum)
			continue
		}
		if strings.HasPrefix(trimmed, "{/key") {
			closeControlEntry(entries, "key", lineNum)
			continue
		}

		closeTags := findCloseTags(line)
		for _, name := range closeTags {
			closeHTMLTag(entries, &tagStack, name, lineNum)
		}

		startIdx := 0
		for {
			idx := strings.Index(line[startIdx:], "<")
			if idx == -1 {
				break
			}
			idx += startIdx
			if idx+1 >= len(line) {
				break
			}
			next := line[idx+1]
			if next == '/' || next == '!' || next == '?' {
				startIdx = idx + 1
				continue
			}
			tagName, consumed := readTagName(line[idx+1:])
			tagNameLower := strings.ToLower(tagName)
			if tagName == "" || tagNameLower == "script" || tagNameLower == "style" {
				startIdx = idx + 1
				continue
			}
			openEnd, tagText := scanOpenTag(lines, i, idx)
			entry, ok := buildTagEntry(tagText, lineNum, openEnd+1, opts)
			if ok {
				entries = append(entries, entry)
				entryIndex := len(entries) - 1
				selfClosing := isSelfClosing(tagText) || isVoidTag(tagNameLower)
				if selfClosing {
					entries[entryIndex].EndLine = openEnd + 1
				} else {
					tagStack = append(tagStack, htmlTagOpen{
						name:        tagName,
						startLine:   lineNum,
						openEndLine: openEnd + 1,
						entryIndex:  entryIndex,
					})
				}
			}
			if openEnd > i {
				i = openEnd
				break
			}
			startIdx = idx + consumed + 1
		}
	}
	return entries
}

func readTagName(raw string) (string, int) {
	i := 0
	for i < len(raw) && unicode.IsSpace(rune(raw[i])) {
		i++
	}
	start := i
	if i >= len(raw) || !isTagNameStart(raw[i]) {
		return "", 0
	}
	i++
	for i < len(raw) && isTagNameChar(raw[i]) {
		i++
	}
	return raw[start:i], i
}

func isTagNameStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isTagNameChar(b byte) bool {
	if isTagNameStart(b) || (b >= '0' && b <= '9') {
		return true
	}
	switch b {
	case ':', '_', '-':
		return true
	default:
		return false
	}
}

func findCloseTags(line string) []string {
	matches := htmlClose.FindAllStringSubmatch(line, -1)
	if len(matches) == 0 {
		return nil
	}
	names := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) > 1 {
			names = append(names, match[1])
		}
	}
	return names
}

func closeHTMLTag(entries []lang.StructureEntry, stack *[]htmlTagOpen, tagName string, lineNum int) {
	if len(*stack) == 0 || tagName == "" {
		return
	}
	matchIndex := -1
	for i := len(*stack) - 1; i >= 0; i-- {
		if tagNameMatches((*stack)[i].name, tagName) {
			matchIndex = i
			break
		}
	}
	if matchIndex == -1 {
		return
	}
	entryIndex := (*stack)[matchIndex].entryIndex
	if entryIndex >= 0 && entryIndex < len(entries) {
		entries[entryIndex].EndLine = lineNum
	}
	*stack = append((*stack)[:matchIndex], (*stack)[matchIndex+1:]...)
}

func tagNameMatches(openName string, closeName string) bool {
	if isComponentTag(openName) {
		return openName == closeName
	}
	return strings.EqualFold(openName, closeName)
}

func isSelfClosing(tagText string) bool {
	return strings.HasSuffix(strings.TrimSpace(tagText), "/>")
}

func isVoidTag(tagName string) bool {
	switch strings.ToLower(tagName) {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr":
		return true
	default:
		return false
	}
}

func parseCSSEntries(lines []string, blocks []tagBlock) []lang.StructureEntry {
	var entries []lang.StructureEntry
	for _, block := range blocks {
		start := block.openEndLine + 1
		end := block.endLine - 1
		if start < 1 {
			start = 1
		}
		if end > len(lines) {
			end = len(lines)
		}
		for i := start; i <= end; i++ {
			line := strings.TrimSpace(lines[i-1])
			if line == "" || strings.HasPrefix(line, "/*") {
				continue
			}
			idx := strings.Index(line, "{")
			if idx == -1 {
				continue
			}
			selector := strings.TrimSpace(line[:idx])
			selector = strings.Join(strings.Fields(selector), " ")
			if selector == "" {
				continue
			}
			entries = append(entries, lang.StructureEntry{
				StartLine: i,
				EndLine:   i,
				Signature: selector,
				Name:      selector,
				Kind:      "css",
			})
		}
	}
	return entries
}

func lineInBlocks(line int, blocks []tagBlock) bool {
	for _, block := range blocks {
		if line >= block.startLine && line <= block.endLine {
			return true
		}
	}
	return false
}

func buildTagEntry(tagText string, startLine int, endLine int, opts svelteOptions) (lang.StructureEntry, bool) {
	tagText = strings.TrimSpace(tagText)
	if !strings.HasPrefix(tagText, "<") {
		return lang.StructureEntry{}, false
	}
	closeIdx := strings.LastIndex(tagText, ">")
	if closeIdx == -1 {
		closeIdx = len(tagText)
	}
	tagText = strings.TrimSpace(tagText[1:closeIdx])
	if tagText == "" {
		return lang.StructureEntry{}, false
	}
	parts := strings.Fields(tagText)
	if len(parts) == 0 {
		return lang.StructureEntry{}, false
	}
	tagName := parts[0]
	attrText := strings.TrimSpace(strings.TrimPrefix(tagText, tagName))
	if tagName == "script" || tagName == "style" {
		return lang.StructureEntry{}, false
	}
	isComponent := isComponentTag(tagName)
	filter := opts.tagFilter
	if isComponent {
		filter = opts.componentFilter
	}
	idVal := ""
	classVals := []string{}
	if !isComponent {
		if attrAllowed("id", filter) {
			idVal = extractID(attrText)
		}
		if attrAllowed("class", filter) {
			classVals = extractClasses(attrText)
		}
	}
	listeners := []string{}
	if filter.allowAll || filter.allowOn {
		listeners = extractListeners(attrText, opts)
	}
	allowIdent := !isComponent
	allowKeyOnExpr := true
	if isComponent && opts.exprPolicy == "literal_only" {
		allowIdent = false
		allowKeyOnExpr = false
	}
	includeIDClass := isComponent
	attrTokens := extractAttributeTokens(attrText, allowIdent, allowKeyOnExpr, includeIDClass, filter)

	var tokens []string
	if isComponent {
		tokens = []string{"component", tagName}
	} else {
		selector := tagName
		if idVal != "" {
			selector += "#" + idVal
		}
		for _, className := range classVals {
			selector += "." + className
		}
		tokens = []string{selector}
	}
	tokens = append(tokens, listeners...)
	tokens = append(tokens, attrTokens...)
	signature := strings.Join(tokens, " ")
	return lang.StructureEntry{
		StartLine: startLine,
		EndLine:   endLine,
		Signature: signature,
		Name:      tagName,
		Kind:      pickTagKind(isComponent),
	}, true
}

func extractID(attrText string) string {
	match := htmlIDRe.FindStringSubmatch(attrText)
	if len(match) < 2 {
		return ""
	}
	value, ok := attrValueToken(match[1], true)
	if !ok {
		return ""
	}
	return sanitizeHTMLToken(value)
}

func extractClasses(attrText string) []string {
	match := htmlClass.FindStringSubmatch(attrText)
	if len(match) < 2 {
		return nil
	}
	value := match[1]
	if strings.HasPrefix(value, "{") {
		return nil
	}
	value = strings.Trim(value, `"'`)
	value = stripSvelteExpressions(value)
	fields := strings.Fields(value)
	classes := make([]string, 0, len(fields))
	for _, field := range fields {
		if strings.Contains(field, "{") || strings.Contains(field, "}") {
			continue
		}
		field = sanitizeHTMLToken(field)
		if field != "" {
			classes = append(classes, field)
		}
	}
	return classes
}

func extractListeners(attrText string, opts svelteOptions) []string {
	matches := htmlOnRe.FindAllStringSubmatch(attrText, -1)
	if len(matches) == 0 {
		return nil
	}
	listeners := make([]string, 0, len(matches))
	for _, match := range matches {
		event := ""
		if len(match) > 1 {
			event = match[1]
		}
		if event == "" && len(match) > 2 {
			event = match[2]
		}
		event = sanitizeHTMLToken(event)
		if event == "" {
			continue
		}
		handler := ""
		if len(match) > 3 {
			handler = normalizeHandler(match[3])
		}
		if handler == "" || !opts.showEventValue {
			listeners = append(listeners, event)
			continue
		}
		handler = applyQualifier(handler, opts.handlerQualifier)
		handler = sanitizeHTMLToken(handler)
		if handler == "" {
			listeners = append(listeners, event)
			continue
		}
		listeners = append(listeners, event+opts.eventValueSeparator+handler)
	}
	return listeners
}

func extractAttributeTokens(attrText string, allowIdent bool, allowKeyOnExpr bool, includeIDClass bool, filter attrFilter) []string {
	matches := htmlAttrRe.FindAllStringSubmatch(attrText, -1)
	if len(matches) == 0 {
		return nil
	}
	tokens := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		name := match[1]
		if isEventAttrName(name) {
			continue
		}
		if !includeIDClass && (name == "id" || name == "class") {
			continue
		}
		if isEventModifier(name) {
			continue
		}
		if !attrAllowed(name, filter) {
			continue
		}
		value, ok := attrValueToken(match[2], allowIdent)
		if !ok {
			if allowKeyOnExpr {
				tokens = append(tokens, sanitizeHTMLToken(name))
			}
			continue
		}
		name = sanitizeHTMLToken(name)
		value = sanitizeHTMLToken(value)
		if name == "" || value == "" {
			continue
		}
		tokens = append(tokens, name+"."+value)
	}
	return tokens
}

func extractAttrValue(tagText string, key string) string {
	key = strings.ToLower(key)
	matches := htmlAttrRe.FindAllStringSubmatch(tagText, -1)
	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		if strings.ToLower(match[1]) != key {
			continue
		}
		value, ok := attrValueToken(match[2], true)
		if ok {
			return value
		}
		return ""
	}
	return ""
}

func attrValueToken(value string, allowIdent bool) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", false
	}
	if strings.HasPrefix(value, "{") && strings.HasSuffix(value, "}") {
		inner := strings.TrimSpace(value[1 : len(value)-1])
		if inner == "" {
			return "", false
		}
		if isLiteralValue(inner) {
			return normalizeLiteral(inner), true
		}
		if allowIdent {
			if ident := identRe.FindString(inner); ident != "" && ident == inner {
				return ident, true
			}
		}
		return "", false
	}
	if strings.HasPrefix(value, "\"") || strings.HasPrefix(value, "'") {
		value = strings.Trim(value, `"'`)
		fields := strings.Fields(value)
		if len(fields) > 0 {
			return strings.Join(fields, ","), true
		}
	}
	return "", false
}

func sanitizeHTMLToken(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	value = strings.ReplaceAll(value, ":", ".")
	return value
}

func stripSvelteExpressions(value string) string {
	var builder strings.Builder
	depth := 0
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch == '{' {
			depth++
			continue
		}
		if ch == '}' {
			if depth > 0 {
				depth--
				continue
			}
		}
		if depth == 0 {
			builder.WriteByte(ch)
		}
	}
	return builder.String()
}

func isLiteralValue(expr string) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return false
	}
	if strings.HasPrefix(expr, "\"") || strings.HasPrefix(expr, "'") {
		return true
	}
	for _, r := range expr {
		if !(unicode.IsDigit(r) || r == '.' || r == '-') {
			return false
		}
	}
	return true
}

func normalizeLiteral(expr string) string {
	expr = strings.TrimSpace(expr)
	if strings.HasPrefix(expr, "\"") || strings.HasPrefix(expr, "'") {
		expr = strings.Trim(expr, `"'`)
	}
	fields := strings.Fields(expr)
	if len(fields) > 0 {
		return strings.Join(fields, ",")
	}
	return expr
}

func extractEventHandler(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "{") && strings.HasSuffix(value, "}") {
		value = strings.TrimSpace(value[1 : len(value)-1])
	}
	if value == "" {
		return ""
	}
	if match := handlerRe.FindStringSubmatch(value); len(match) > 1 {
		return match[1]
	}
	if ident := identRe.FindString(value); ident != "" && ident == value {
		return ident
	}
	return ""
}

func normalizeHandler(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "{") && strings.HasSuffix(value, "}") {
		value = strings.TrimSpace(value[1 : len(value)-1])
	}
	if value == "" {
		return ""
	}
	if match := handlerRe.FindStringSubmatch(value); len(match) > 1 {
		return match[1]
	}
	if ident := identRe.FindString(value); ident != "" && ident == value {
		return ident
	}
	return ""
}

func applyQualifier(handler string, qualifier string) string {
	handler = strings.TrimSpace(handler)
	if handler == "" {
		return ""
	}
	switch qualifier {
	case "tail", "drop_prefix":
		if idx := strings.LastIndex(handler, "."); idx != -1 && idx+1 < len(handler) {
			return handler[idx+1:]
		}
	}
	return handler
}

func normalizeTemplateExpr(value string) string {
	value = strings.TrimSpace(value)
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

func parseControlStart(trimmed string, lineNum int, kind string) *lang.StructureEntry {
	prefix := "{#" + kind
	if !strings.HasPrefix(trimmed, prefix) {
		return nil
	}
	expr := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(trimmed, prefix), "}"))
	if kind == "if" {
		expr = normalizeTemplateExpr(expr)
	}
	signature := kind + " " + expr
	signature = strings.TrimSpace(signature)
	return &lang.StructureEntry{
		StartLine: lineNum,
		EndLine:   0,
		Signature: signature,
		Name:      kind,
		Kind:      kind,
	}
}

func closeControlEntry(entries []lang.StructureEntry, kind string, lineNum int) {
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Kind == kind && entries[i].EndLine == 0 {
			entries[i].EndLine = lineNum
			return
		}
	}
}

func isComponentTag(tagName string) bool {
	if tagName == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(tagName)
	return unicode.IsUpper(r)
}

func pickTagKind(isComponent bool) string {
	if isComponent {
		return "component"
	}
	return "tag"
}

func isEventModifier(name string) bool {
	switch name {
	case "capture", "once", "preventDefault", "stopPropagation", "stopImmediatePropagation", "passive", "nonpassive", "self", "trusted":
		return true
	default:
		return false
	}
}
