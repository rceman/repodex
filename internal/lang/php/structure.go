package php

import (
	"path/filepath"
	"strings"
	"unicode"

	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/textutil"
)

// PHPStructureExtractor extracts namespace, type, and function structure entries.
type PHPStructureExtractor struct{}

type openBlock struct {
	entryIndex int
	startDepth int
	started    bool
	isClass    bool
}

type scanResult struct {
	code       string
	openBraces int
}

// Structure scans a PHP file and returns structure entries using brace depth heuristics.
func (PHPStructureExtractor) Structure(path string, src []byte) ([]lang.StructureEntry, error) {
	if !strings.EqualFold(filepath.Ext(path), ".php") {
		return nil, nil
	}
	normalized := textutil.NormalizeNewlinesString(string(src))
	lines := strings.Split(normalized, "\n")

	entries := make([]lang.StructureEntry, 0, len(lines)/4)
	var blocks []openBlock
	var braceDepth int
	inBlockComment := false

	for i, raw := range lines {
		lineNum := i + 1
		prevDepth := braceDepth
		result := scanLine(raw, &braceDepth, &inBlockComment)
		trimmed := strings.TrimSpace(result.code)

		if trimmed != "" && !strings.HasPrefix(trimmed, "<?") {
			lowered := strings.ToLower(trimmed)
			if strings.HasPrefix(lowered, "namespace ") {
				if strings.Contains(trimmed, ";") {
					name := extractNamespaceName(trimmed)
					entries = append(entries, lang.StructureEntry{
						StartLine: lineNum,
						EndLine:   lineNum,
						Signature: normalizeSignature(trimmed),
						Name:      name,
						Kind:      "namespace",
					})
				}
			} else {
				core := stripLeadingModifiers(trimmed)
				coreLower := strings.ToLower(core)
				switch {
				case strings.HasPrefix(coreLower, "class "):
					blocks = appendBlockEntry(&entries, blocks, "class", extractNameAfter(core, "class"), trimmed, lineNum, prevDepth, result.openBraces > 0)
				case strings.HasPrefix(coreLower, "interface "):
					blocks = appendBlockEntry(&entries, blocks, "interface", extractNameAfter(core, "interface"), trimmed, lineNum, prevDepth, result.openBraces > 0)
				case strings.HasPrefix(coreLower, "trait "):
					blocks = appendBlockEntry(&entries, blocks, "trait", extractNameAfter(core, "trait"), trimmed, lineNum, prevDepth, result.openBraces > 0)
				case strings.HasPrefix(coreLower, "enum "):
					blocks = appendBlockEntry(&entries, blocks, "enum", extractNameAfter(core, "enum"), trimmed, lineNum, prevDepth, result.openBraces > 0)
				case strings.HasPrefix(coreLower, "function "):
					name := extractNameAfter(core, "function")
					if name != "" {
						kind := "func"
						if hasOpenClass(blocks) {
							kind = "method"
						}
						if result.openBraces == 0 && strings.HasSuffix(strings.TrimSpace(trimmed), ";") {
							sig := normalizeSignature(trimSignature(trimmed))
							entries = append(entries, lang.StructureEntry{
								StartLine: lineNum,
								EndLine:   lineNum,
								Signature: sig,
								Name:      name,
								Kind:      kind,
							})
						} else {
							blocks = appendBlockEntry(&entries, blocks, kind, name, trimmed, lineNum, prevDepth, result.openBraces > 0)
						}
					}
				}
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
				entries[top.entryIndex].EndLine = lineNum
			}
			blocks = blocks[:len(blocks)-1]
		}
	}

	lastLine := len(lines)
	for _, blk := range blocks {
		if entries[blk.entryIndex].EndLine != 0 {
			continue
		}
		if blk.started {
			entries[blk.entryIndex].EndLine = lastLine
		} else {
			entries[blk.entryIndex].EndLine = entries[blk.entryIndex].StartLine
		}
	}

	output := entries[:0]
	for _, entry := range entries {
		if entry.StartLine <= 0 {
			continue
		}
		if entry.EndLine <= 0 || entry.EndLine < entry.StartLine {
			entry.EndLine = entry.StartLine
		}
		entry.Signature = normalizeSignature(entry.Signature)
		output = append(output, entry)
	}
	return output, nil
}

func appendBlockEntry(entries *[]lang.StructureEntry, blocks []openBlock, kind, name, raw string, lineNum int, startDepth int, started bool) []openBlock {
	if name == "" {
		return blocks
	}
	sig := normalizeSignature(trimSignature(raw))
	*entries = append(*entries, lang.StructureEntry{
		StartLine: lineNum,
		Signature: sig,
		Name:      name,
		Kind:      kind,
	})
	blocks = append(blocks, openBlock{
		entryIndex: len(*entries) - 1,
		startDepth: startDepth,
		started:    started,
		isClass:    kind == "class" || kind == "interface" || kind == "trait" || kind == "enum",
	})
	return blocks
}

func hasOpenClass(blocks []openBlock) bool {
	for i := len(blocks) - 1; i >= 0; i-- {
		if blocks[i].isClass && blocks[i].started {
			return true
		}
	}
	return false
}

func stripLeadingModifiers(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return strings.TrimSpace(line)
	}
	idx := 0
	for idx < len(fields) {
		switch strings.ToLower(fields[idx]) {
		case "abstract", "final", "readonly", "public", "protected", "private", "static":
			idx++
		default:
			goto done
		}
	}
done:
	if idx == 0 {
		return strings.TrimSpace(line)
	}
	return strings.Join(fields[idx:], " ")
}

func extractNamespaceName(line string) string {
	lowered := strings.ToLower(line)
	pos := strings.Index(lowered, "namespace ")
	if pos == -1 {
		return ""
	}
	rest := strings.TrimSpace(line[pos+len("namespace "):])
	if idx := strings.IndexAny(rest, ";{"); idx >= 0 {
		rest = rest[:idx]
	}
	return strings.TrimSpace(rest)
}

func extractNameAfter(line, keyword string) string {
	pos := strings.Index(strings.ToLower(line), keyword+" ")
	if pos == -1 {
		return ""
	}
	rest := strings.TrimSpace(line[pos+len(keyword)+1:])
	rest = strings.TrimSpace(strings.TrimPrefix(rest, "&"))
	return extractIdentifier(rest)
}

func extractIdentifier(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r == '\\' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
		break
	}
	return b.String()
}

func trimSignature(raw string) string {
	sig := strings.TrimSpace(raw)
	if idx := strings.Index(sig, "{"); idx >= 0 {
		sig = sig[:idx]
	}
	sig = strings.TrimSpace(sig)
	if strings.HasSuffix(sig, ";") {
		sig = strings.TrimSpace(strings.TrimSuffix(sig, ";"))
	}
	return sig
}

func scanLine(line string, braceDepth *int, inBlockComment *bool) scanResult {
	var b strings.Builder
	inString := false
	var stringDelim rune
	openBraces := 0

	for i := 0; i < len(line); i++ {
		ch := rune(line[i])
		if *inBlockComment {
			if ch == '*' && i+1 < len(line) && rune(line[i+1]) == '/' {
				*inBlockComment = false
				i++
			}
			continue
		}

		if !inString && ch == '#' {
			break
		}
		if !inString && ch == '/' && i+1 < len(line) {
			next := rune(line[i+1])
			if next == '/' {
				break
			}
			if next == '*' {
				*inBlockComment = true
				i++
				continue
			}
		}

		if ch == '"' || ch == '\'' || ch == '`' {
			if inString && ch == stringDelim {
				inString = false
			} else if !inString {
				inString = true
				stringDelim = ch
			}
			b.WriteRune(ch)
			continue
		}

		if !inString {
			switch ch {
			case '{':
				(*braceDepth)++
				openBraces++
			case '}':
				if *braceDepth > 0 {
					(*braceDepth)--
				}
			}
		}
		b.WriteRune(ch)
	}

	return scanResult{code: b.String(), openBraces: openBraces}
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
	return strings.TrimSpace(b.String())
}
