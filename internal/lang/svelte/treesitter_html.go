package svelte

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/lang/svelte/treesitter"
)

var errSvelteTreeSitter = errors.New("svelte tree-sitter parse failed")

func parseHTMLEntries(src string, lines []string, scripts []tagBlock, styles []tagBlock, opts svelteOptions) ([]lang.StructureEntry, error) {
	_ = scripts
	_ = styles
	result, err := treesitter.Extract([]byte(src))
	if err != nil {
		setHTMLParser(htmlParserRegex)
		if errors.Is(err, treesitter.ErrNoLanguage) {
			return parseHTMLEntriesRegex(lines, scripts, styles, opts), nil
		}
		if opts.regexFallback {
			return parseHTMLEntriesRegex(lines, scripts, styles, opts), nil
		}
		return nil, fmt.Errorf("%w: %v", errSvelteTreeSitter, err)
	}
	defer treesitter.DeleteTree(result.Tree)
	setHTMLParser(htmlParserTS)

	lineStarts := buildLineStarts(src)
	entries := make([]lang.StructureEntry, 0, len(result.Elements))
	entries = append(entries, parseControlEntries(lines)...)

	for _, element := range result.Elements {
		startLine := lineForByte(lineStarts, element.StartTag.Start)
		if lineInBlocks(startLine, scripts) || lineInBlocks(startLine, styles) {
			continue
		}
		endLine := startLine
		if element.CloseSpan.End > element.CloseSpan.Start {
			endLine = lineForByte(lineStarts, element.CloseSpan.End-1)
		}
		entry, ok := buildTagEntryFromAST(element, startLine, endLine, opts)
		if ok {
			entries = append(entries, entry)
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].StartLine != entries[j].StartLine {
			return entries[i].StartLine < entries[j].StartLine
		}
		return entries[i].Signature < entries[j].Signature
	})

	return entries, nil
}

func buildLineStarts(src string) []int {
	starts := []int{0}
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

func lineForByte(starts []int, offset int) int {
	if offset <= 0 {
		return 1
	}
	idx := sort.Search(len(starts), func(i int) bool { return starts[i] > offset })
	if idx == 0 {
		return 1
	}
	return idx
}

func parseControlEntries(lines []string) []lang.StructureEntry {
	var entries []lang.StructureEntry
	for i := 0; i < len(lines); i++ {
		lineNum := i + 1
		trimmed := strings.TrimSpace(lines[i])
		switch {
		case strings.HasPrefix(trimmed, "{#each"):
			if entry := parseControlStart(trimmed, lineNum, "each"); entry != nil {
				entries = append(entries, *entry)
			}
		case strings.HasPrefix(trimmed, "{#if"):
			if entry := parseControlStart(trimmed, lineNum, "if"); entry != nil {
				entries = append(entries, *entry)
			}
		case strings.HasPrefix(trimmed, "{#await"):
			if entry := parseControlStart(trimmed, lineNum, "await"); entry != nil {
				entries = append(entries, *entry)
			}
		case strings.HasPrefix(trimmed, "{#key"):
			if entry := parseControlStart(trimmed, lineNum, "key"); entry != nil {
				entries = append(entries, *entry)
			}
		case strings.HasPrefix(trimmed, "{/each"):
			closeControlEntry(entries, "each", lineNum)
		case strings.HasPrefix(trimmed, "{/if"):
			closeControlEntry(entries, "if", lineNum)
		case strings.HasPrefix(trimmed, "{/await"):
			closeControlEntry(entries, "await", lineNum)
		case strings.HasPrefix(trimmed, "{/key"):
			closeControlEntry(entries, "key", lineNum)
		}
	}
	return entries
}

func buildTagEntryFromAST(element treesitter.ElementNode, startLine int, endLine int, opts svelteOptions) (lang.StructureEntry, bool) {
	tagName := element.Name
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
	listeners := []string{}
	attrTokens := []string{}

	for _, attr := range element.Attrs {
		name := strings.ToLower(strings.TrimSpace(attr.Name))
		if name == "" {
			continue
		}
		value := strings.TrimSpace(attr.Value)
		if !isComponent && name == "id" && attrAllowed("id", filter) {
			if token, ok := attrValueToken(value, true); ok {
				idVal = sanitizeHTMLToken(token)
			}
			continue
		}
		if !isComponent && name == "class" && attrAllowed("class", filter) {
			classVals = append(classVals, parseClassValues(value)...)
			continue
		}
		if isEventAttrName(name) || isEventModifier(name) {
			continue
		}
		if !attrAllowed(name, filter) {
			continue
		}
		allowIdent := !isComponent
		allowKeyOnExpr := true
		if isComponent && opts.exprPolicy == "literal_only" {
			allowIdent = false
			allowKeyOnExpr = false
		}
		if token, ok := attrValueToken(value, allowIdent); ok {
			name = sanitizeHTMLToken(name)
			value = sanitizeHTMLToken(token)
			if name != "" && value != "" {
				attrTokens = append(attrTokens, name+"."+value)
			}
		} else if allowKeyOnExpr {
			attrTokens = append(attrTokens, sanitizeHTMLToken(name))
		}
	}

	if filter.allowAll || filter.allowOn {
		events := element.Events
		if len(events) == 0 {
			events = deriveEventsFromAttrs(element.Attrs)
		}
		for _, event := range events {
			name := sanitizeHTMLToken(event.Name)
			if name == "" {
				continue
			}
			handler := ""
			if opts.showEventValue {
				handler = normalizeHandler(event.Handler)
				handler = applyQualifier(handler, opts.handlerQualifier)
				handler = sanitizeHTMLToken(handler)
			}
			if handler == "" || !opts.showEventValue {
				listeners = append(listeners, name)
				continue
			}
			listeners = append(listeners, name+opts.eventValueSeparator+handler)
		}
	}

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
	return lang.StructureEntry{
		StartLine: startLine,
		EndLine:   endLine,
		Signature: strings.Join(tokens, " "),
		Name:      tagName,
		Kind:      pickTagKind(isComponent),
	}, true
}

func deriveEventsFromAttrs(attrs []treesitter.ElementAttr) []treesitter.ElementEvent {
	var out []treesitter.ElementEvent
	for _, attr := range attrs {
		name := strings.TrimSpace(attr.Name)
		if name == "" {
			continue
		}
		eventName := ""
		if strings.HasPrefix(name, "on:") {
			eventName = strings.TrimPrefix(name, "on:")
		} else if strings.HasPrefix(name, "on") && len(name) > len("on") {
			eventName = name[len("on"):]
		} else {
			continue
		}
		parts := strings.Split(eventName, "|")
		if len(parts) == 0 {
			continue
		}
		event := strings.TrimSpace(parts[0])
		if event == "" {
			continue
		}
		mods := make([]string, 0, len(parts)-1)
		for _, mod := range parts[1:] {
			mod = strings.TrimSpace(mod)
			if mod != "" {
				mods = append(mods, mod)
			}
		}
		out = append(out, treesitter.ElementEvent{
			Name:      event,
			Modifiers: mods,
			Handler:   strings.TrimSpace(attr.Value),
			Span:      attr.ValueSpan,
		})
	}
	return out
}

func parseClassValues(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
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
