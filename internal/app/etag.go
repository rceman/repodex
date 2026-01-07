package app

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/memkit/repodex/internal/fetch"
)

const etagPrefix = "repodex-etag-v1\n"

func runETag(root string, path string, start int, end int) error {
	lines, err := readFileLines(root, path)
	if err != nil {
		return err
	}
	if err := validateRange(lines, start, end); err != nil {
		return err
	}
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	formatted := formatRangeLines(lines, start, end, cfg.LinesSeparator, false)
	etag := computeRangeETag(path, start, end, formatted)
	_, err = fmt.Fprintln(os.Stdout, etag)
	return err
}

func computeRangeETag(path string, start int, end int, formatted []string) string {
	h := sha256.New()
	_, _ = io.WriteString(h, etagPrefix)
	_, _ = io.WriteString(h, path)
	_, _ = io.WriteString(h, "\n")
	_, _ = io.WriteString(h, fmt.Sprintf("%d-%d\n", start, end))
	_, _ = io.WriteString(h, formatFragment(formatted))
	sum := h.Sum(nil)
	hexDigest := hex.EncodeToString(sum)
	prefix := hexDigest[:6]
	mid := hexDigest[30:34]
	suffix := hexDigest[len(hexDigest)-6:]
	return prefix + mid + suffix
}

func formatFragment(formatted []string) string {
	if len(formatted) == 0 {
		return ""
	}
	return strings.Join(formatted, "\n") + "\n"
}

func readFileLines(root string, path string) ([]string, error) {
	fullPath, err := fetch.ResolvePath(root, path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", path)
		}
		return nil, err
	}
	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", path)
		}
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("file not found: %s", path)
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", path)
		}
		return nil, err
	}
	text := string(data)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return []string{}, nil
	}
	return strings.Split(text, "\n"), nil
}

func validateRange(lines []string, start int, end int) error {
	if start <= 0 || end < start {
		return fmt.Errorf("invalid line range %d-%d", start, end)
	}
	if len(lines) == 0 || start > len(lines) || end > len(lines) {
		return fmt.Errorf("range out of bounds %d-%d", start, end)
	}
	return nil
}

func formatRangeLines(lines []string, start int, end int, sep string, jsonOut bool) []string {
	formatted := make([]string, 0, end-start+1)
	for i := start; i <= end; i++ {
		if !jsonOut && start == end {
			formatted = append(formatted, lines[i-1])
		} else {
			formatted = append(formatted, formatLineWithSeparator(i, lines[i-1], sep))
		}
	}
	return formatted
}
