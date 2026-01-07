package app

import "fmt"

func formatLineWithSeparator(lineNo int, line string, sep string) string {
	return fmt.Sprintf("%d%s%s", lineNo, sep, line)
}
