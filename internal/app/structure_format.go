package app

import (
	"fmt"
	"strings"

	"github.com/memkit/repodex/internal/lang"
)

func formatStructureLine(line string, mode string) string {
	if strings.TrimSpace(mode) != "compact" {
		return line
	}
	rangePart, signature, ok := splitRangeSignature(line)
	if !ok {
		return line
	}
	signature = compactSignature(signature)
	signature = stripBackticks(signature)
	signature = strings.ReplaceAll(signature, "{", " ")
	signature = strings.ReplaceAll(signature, "}", " ")
	signature = strings.ReplaceAll(signature, ";", " ")
	signature = strings.ReplaceAll(signature, ",", " ")
	signature = strings.Join(strings.Fields(signature), " ")
	if signature == "" {
		return rangePart
	}
	return rangePart + " " + signature
}

func formatStructureEntryLine(entry lang.StructureEntry, mode string, compress bool, noRangeSeparator bool) string {
	if entry.Kind == "group" {
		return entry.Signature
	}
	separator := ": "
	if noRangeSeparator {
		separator = " "
	}
	line := fmt.Sprintf("%s%s%s", formatRange(entry.StartLine, entry.EndLine, compress), separator, entry.Signature)
	return formatStructureLine(line, mode)
}

func formatRange(start int, end int, compress bool) string {
	if compress && start == end {
		return fmt.Sprintf("%d", start)
	}
	return fmt.Sprintf("%d-%d", start, end)
}

func splitRangeSignature(line string) (string, string, bool) {
	idx := strings.Index(line, ":")
	spaceIdx := strings.Index(line, " ")
	if idx != -1 && (spaceIdx == -1 || idx < spaceIdx) {
		rangePart := strings.TrimSpace(line[:idx])
		signature := strings.TrimSpace(line[idx+1:])
		if rangePart == "" || signature == "" {
			return "", "", false
		}
		return rangePart, signature, true
	}
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return "", "", false
	}
	rangePart := fields[0]
	if !isRangeToken(rangePart) {
		return "", "", false
	}
	signature := strings.TrimSpace(line[len(rangePart):])
	if signature == "" {
		return "", "", false
	}
	return rangePart, signature, true
}

func isRangeToken(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch == '-' {
			if i == 0 || i == len(value)-1 {
				return false
			}
			continue
		}
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

func compactSignature(signature string) string {
	signature = strings.TrimSpace(signature)
	if strings.HasPrefix(signature, "func (") {
		closeIdx := strings.Index(signature, ")")
		if closeIdx != -1 {
			receiver := strings.TrimSpace(signature[len("func ("):closeIdx])
			receiverType := receiverType(receiver)
			rest := strings.TrimSpace(signature[closeIdx+1:])
			if receiverType != "" && rest != "" {
				signature = "func " + receiverType + "." + rest
			}
		}
	}
	signature = strings.ReplaceAll(signature, "(", " ")
	signature = strings.ReplaceAll(signature, ")", " ")
	signature = strings.ReplaceAll(signature, " :", ":")
	return signature
}

func receiverType(receiver string) string {
	fields := strings.Fields(receiver)
	if len(fields) == 0 {
		return ""
	}
	return fields[len(fields)-1]
}

func stripBackticks(value string) string {
	var builder strings.Builder
	inTag := false
	for _, r := range value {
		if r == '`' {
			inTag = !inTag
			continue
		}
		if inTag {
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}
