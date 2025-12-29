package app

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/memkit/repodex/internal/fetch"
)

type readPathMode int

const (
	readPathPreview readPathMode = iota
	readPathHeadOnly
	readPathTailOnly
)

type readPathRequest struct {
	Path    string
	Mode    readPathMode
	Head    int
	Tail    int
	Page    int
	PageSet bool
}

func parseReadPathArgs(args []string) (readPathRequest, bool, error) {
	if len(args) == 0 {
		return readPathRequest{}, false, nil
	}
	if isExplicitCommand(args[0]) {
		return readPathRequest{}, false, nil
	}
	if _, _, ok, err := parseLineRange(args[0]); ok || err != nil {
		return readPathRequest{}, false, nil
	}
	repoRoot, err := resolveRepoRoot(".")
	if err != nil {
		return readPathRequest{}, false, nil
	}
	return parseReadPathArgsWithRoot(repoRoot, args)
}

func parseReadPathArgsWithRoot(root string, args []string) (readPathRequest, bool, error) {
	if len(args) == 0 {
		return readPathRequest{}, false, nil
	}
	if isExplicitCommand(args[0]) {
		return readPathRequest{}, false, nil
	}
	if _, _, ok, err := parseLineRange(args[0]); ok || err != nil {
		return readPathRequest{}, false, nil
	}
	fullPath, err := fetch.ResolvePath(root, args[0])
	if err != nil {
		return readPathRequest{}, true, err
	}
	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return readPathRequest{}, false, nil
		}
		return readPathRequest{}, true, err
	}
	if info.IsDir() {
		return readPathRequest{}, false, nil
	}

	req := readPathRequest{
		Path: args[0],
		Mode: readPathPreview,
		Head: 100,
		Tail: 100,
	}
	if len(args) == 1 {
		return req, true, nil
	}

	tailArgs := args[1:]
	if len(tailArgs) == 1 {
		token := tailArgs[0]
		if strings.HasPrefix(token, "p:") {
			page, err := parseNonNegativeInt(strings.TrimPrefix(token, "p:"))
			if err != nil {
				return readPathRequest{}, true, err
			}
			req.Page = page
			req.PageSet = true
			return req, true, nil
		}
		if strings.HasPrefix(token, "-") {
			count, err := parsePositiveInt(strings.TrimPrefix(token, "-"))
			if err != nil {
				return readPathRequest{}, true, err
			}
			req.Mode = readPathTailOnly
			req.Tail = count
			return req, true, nil
		}
		count, err := parsePositiveInt(token)
		if err != nil {
			return readPathRequest{}, true, err
		}
		req.Mode = readPathHeadOnly
		req.Head = count
		return req, true, nil
	}

	for _, token := range tailArgs {
		if strings.HasPrefix(token, "p:") {
			page, err := parseNonNegativeInt(strings.TrimPrefix(token, "p:"))
			if err != nil {
				return readPathRequest{}, true, err
			}
			req.Page = page
			req.PageSet = true
			continue
		}
		return readPathRequest{}, true, fmt.Errorf("unexpected argument %s", token)
	}
	if !req.PageSet {
		return readPathRequest{}, true, fmt.Errorf("unexpected argument %s", tailArgs[0])
	}
	return req, true, nil
}

func parsePositiveInt(raw string) (int, error) {
	if raw == "" || !isDigits(raw) {
		return 0, fmt.Errorf("invalid number %s", raw)
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("invalid number %s", raw)
	}
	return val, nil
}

func parseNonNegativeInt(raw string) (int, error) {
	if raw == "" || !isDigits(raw) {
		return 0, fmt.Errorf("invalid p:%s", raw)
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val < 0 {
		return 0, fmt.Errorf("invalid p:%s", raw)
	}
	return val, nil
}

func runReadPathMode(root string, req readPathRequest) error {
	fullPath, err := fetch.ResolvePath(root, req.Path)
	if err != nil {
		return err
	}
	total, err := countLines(fullPath)
	if err != nil {
		return err
	}
	if total == 0 {
		_, err := fmt.Fprintln(os.Stdout, ">lines=0")
		return err
	}

	header := buildReadPathHeader(req, total)
	if _, err := fmt.Fprintln(os.Stdout, header); err != nil {
		return err
	}

	switch req.Mode {
	case readPathHeadOnly:
		lines, err := readLinesRange(fullPath, 1, req.Head)
		if err != nil {
			return err
		}
		return printLines(lines)
	case readPathTailOnly:
		start := total - req.Tail + 1
		if start < 1 {
			start = 1
		}
		lines, err := readLinesRange(fullPath, start, total)
		if err != nil {
			return err
		}
		return printLines(lines)
	case readPathPreview:
		if req.PageSet && req.Page > 0 {
			start, end := previewPageRange(total, req.Head, req.Tail, req.Page)
			if start <= end {
				skippedAbove := start - 1
				if skippedAbove > 0 {
					if _, err := fmt.Fprintf(os.Stdout, "… +%d lines …\n", skippedAbove); err != nil {
						return err
					}
				}
				lines, err := readLinesRange(fullPath, start, end)
				if err != nil {
					return err
				}
				if err := printLines(lines); err != nil {
					return err
				}
				skippedBelow := total - end
				if skippedBelow > 0 {
					if _, err := fmt.Fprintf(os.Stdout, "… +%d lines …\n", skippedBelow); err != nil {
						return err
					}
				}
			}
			return nil
		}
		headStart, headEnd := previewHeadRange(total, req.Head, req.Page)
		tailStart, tailEnd := previewTailRange(total, req.Tail, req.Page)
		if headStart > headEnd && tailStart > tailEnd {
			return nil
		}
		if headStart <= headEnd && tailStart <= tailEnd && headEnd+1 < tailStart {
			headLines, err := readLinesRange(fullPath, headStart, headEnd)
			if err != nil {
				return err
			}
			if err := printLines(headLines); err != nil {
				return err
			}
			mid := tailStart - headEnd - 1
			if _, err := fmt.Fprintf(os.Stdout, "… +%d lines …\n", mid); err != nil {
				return err
			}
			tailLines, err := readLinesRange(fullPath, tailStart, tailEnd)
			if err != nil {
				return err
			}
			return printLines(tailLines)
		}
		start, end := mergeRanges(headStart, headEnd, tailStart, tailEnd)
		lines, err := readLinesRange(fullPath, start, end)
		if err != nil {
			return err
		}
		return printLines(lines)
	default:
		return nil
	}
}

func buildReadPathHeader(req readPathRequest, total int) string {
	switch req.Mode {
	case readPathHeadOnly:
		return fmt.Sprintf(">lines=%d head=%d", total, req.Head)
	case readPathTailOnly:
		return fmt.Sprintf(">lines=%d tail=%d", total, req.Tail)
	default:
		if req.PageSet && req.Page > 0 {
			show := previewPageCount(total, req.Head, req.Tail, req.Page)
			return fmt.Sprintf(">lines=%d show=%d p=%d", total, show, req.Page)
		}
		return fmt.Sprintf(">lines=%d head=%d tail=%d", total, req.Head, req.Tail)
	}
}

func previewHeadRange(total int, head int, page int) (int, int) {
	start := 1 + page*head
	end := (page + 1) * head
	if end > total {
		end = total
	}
	if start > end {
		return end + 1, end
	}
	return start, end
}

func previewTailRange(total int, tail int, page int) (int, int) {
	start := total - (page+1)*tail + 1
	if start < 1 {
		start = 1
	}
	end := total - page*tail
	if end < 1 {
		end = 1
	}
	if start > end {
		return end + 1, end
	}
	return start, end
}

func previewPageRange(total int, head int, tail int, page int) (int, int) {
	start := 1 + page*head
	end := total - page*tail
	if start < 1 {
		start = 1
	}
	if start > total+1 {
		start = total + 1
	}
	if end > total {
		end = total
	}
	if end < 0 {
		end = 0
	}
	return start, end
}

func previewPageCount(total int, head int, tail int, page int) int {
	start, end := previewPageRange(total, head, tail, page)
	if start > end {
		return 0
	}
	return end - start + 1
}

func mergeRanges(startA, endA, startB, endB int) (int, int) {
	start := startA
	end := endA
	if startA > endA {
		start = startB
		end = endB
	} else if startB <= endB {
		if startB < start {
			start = startB
		}
		if endB > end {
			end = endB
		}
	}
	return start, end
}

func countLines(path string) (int, error) {
	return scanNormalizedLines(path, nil)
}

func readLinesRange(path string, start int, end int) ([]string, error) {
	if start <= 0 || end < start {
		return []string{}, nil
	}
	out := make([]string, 0, end-start+1)
	_, err := scanNormalizedLines(path, func(lineNo int, line string) error {
		if lineNo >= start && lineNo <= end {
			out = append(out, fmt.Sprintf("%d:%s", lineNo, line))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func scanNormalizedLines(path string, visit func(lineNo int, line string) error) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = file.Close()
	}()

	reader := bufio.NewReader(file)
	var buf strings.Builder
	lineNo := 0
	pendingEmpty := 0
	sawCR := false

	emit := func(line string) error {
		lineNo++
		if visit != nil {
			return visit(lineNo, line)
		}
		return nil
	}
	flushPending := func() error {
		for pendingEmpty > 0 {
			if err := emit(""); err != nil {
				return err
			}
			pendingEmpty--
		}
		return nil
	}

	for {
		b, err := reader.ReadByte()
		if err != nil {
			if err == io.EOF {
				if buf.Len() > 0 {
					if err := flushPending(); err != nil {
						return lineNo, err
					}
					if err := emit(buf.String()); err != nil {
						return lineNo, err
					}
				}
				break
			}
			return lineNo, err
		}

		if b == '\n' {
			if sawCR {
				sawCR = false
				continue
			}
			if buf.Len() == 0 {
				pendingEmpty++
				continue
			}
			if err := flushPending(); err != nil {
				return lineNo, err
			}
			if err := emit(buf.String()); err != nil {
				return lineNo, err
			}
			buf.Reset()
			continue
		}
		if b == '\r' {
			if buf.Len() == 0 {
				pendingEmpty++
			} else {
				if err := flushPending(); err != nil {
					return lineNo, err
				}
				if err := emit(buf.String()); err != nil {
					return lineNo, err
				}
				buf.Reset()
			}
			sawCR = true
			continue
		}
		if sawCR {
			sawCR = false
		}
		if pendingEmpty > 0 {
			if err := flushPending(); err != nil {
				return lineNo, err
			}
		}
		buf.WriteByte(b)
	}
	return lineNo, nil
}

func printLines(lines []string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
			return err
		}
	}
	return nil
}
