package app

import "strings"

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

func splitRangeSignature(line string) (string, string, bool) {
	idx := strings.Index(line, ":")
	if idx == -1 {
		return "", "", false
	}
	rangePart := strings.TrimSpace(line[:idx])
	signature := strings.TrimSpace(line[idx+1:])
	if rangePart == "" || signature == "" {
		return "", "", false
	}
	return rangePart, signature, true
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
