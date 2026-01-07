package app

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/fetch"
	"github.com/memkit/repodex/internal/hash"
	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/store"
)

type readPathMode int

const (
	readPathPreview readPathMode = iota
	readPathHeadOnly
	readPathTailOnly
	readPathInfo
)

type readPathRequest struct {
	Path      string
	Mode      readPathMode
	Head      int
	Tail      int
	Page      int
	PageSet   bool
	InfoLevel int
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
		if token == "info" || strings.HasPrefix(token, "info:") {
			level, err := parseInfoLevel(token)
			if err != nil {
				return readPathRequest{}, true, err
			}
			if level == 0 && token == "info" {
				level, err = loadDefaultPathInfoLevel(root)
				if err != nil {
					return readPathRequest{}, true, err
				}
			}
			req.Mode = readPathInfo
			req.InfoLevel = level
			return req, true, nil
		}
		if strings.HasPrefix(token, "p:") {
			rawPage := strings.TrimPrefix(token, "p:")
			page, err := parseNonNegativeInt(rawPage)
			if err != nil {
				return readPathRequest{}, true, err
			}
			if page < 1 {
				return readPathRequest{}, true, fmt.Errorf("invalid p:%s", rawPage)
			}
			req.Page = page - 1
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
			rawPage := strings.TrimPrefix(token, "p:")
			page, err := parseNonNegativeInt(rawPage)
			if err != nil {
				return readPathRequest{}, true, err
			}
			if page < 1 {
				return readPathRequest{}, true, fmt.Errorf("invalid p:%s", rawPage)
			}
			req.Page = page - 1
			req.PageSet = true
			continue
		}
		if token == "info" || strings.HasPrefix(token, "info:") {
			return readPathRequest{}, true, fmt.Errorf("unexpected argument %s", token)
		}
		return readPathRequest{}, true, fmt.Errorf("unexpected argument %s", token)
	}
	if !req.PageSet {
		return readPathRequest{}, true, fmt.Errorf("unexpected argument %s", tailArgs[0])
	}
	return req, true, nil
}

func parseInfoLevel(token string) (int, error) {
	if token == "info" {
		return 0, nil
	}
	if !strings.HasPrefix(token, "info:") {
		return 0, fmt.Errorf("invalid info level %s", token)
	}
	raw := strings.TrimPrefix(token, "info:")
	level, err := parseNonNegativeInt(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid info level %s", token)
	}
	if level > 3 {
		return 0, fmt.Errorf("invalid info level %s", token)
	}
	return level, nil
}

func loadDefaultPathInfoLevel(root string) (int, error) {
	userCfg, _, err := config.LoadUserConfig(store.ConfigPath(root))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	cfg, _, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
	if err != nil {
		return 0, err
	}
	return cfg.DefaultPathInfoLevel, nil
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
	var infoEntries []lang.StructureEntry
	if req.Mode == readPathInfo && req.InfoLevel > 0 {
		infoEntries, err = structureEntries(root, req.Path)
		if err != nil {
			if strings.HasPrefix(err.Error(), "structure: unsupported file type:") {
				infoEntries = nil
			} else {
				return err
			}
		}
	}
	if total == 0 {
		if req.Mode == readPathInfo {
			hashHex, err := fileHashHex(fullPath)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(os.Stdout, "0 %s 0\n", hashHex)
			return err
		}
		_, err = fmt.Fprintln(os.Stdout, ">lines=0")
		return err
	}

	headerRanges, next := readPathHeaderRanges(req, total)
	header := buildReadPathHeader(total, headerRanges, next)
	if req.Mode == readPathInfo {
		hashHex, err := fileHashHex(fullPath)
		if err != nil {
			return err
		}
		pages := previewTotalPages(total, req.Head, req.Tail)
		header = fmt.Sprintf("%d %s %d", total, hashHex, pages)
	}
	if _, err := fmt.Fprintln(os.Stdout, header); err != nil {
		return err
	}
	if req.Mode == readPathInfo && req.InfoLevel > 0 {
		for _, entry := range infoEntries {
			line := formatInfoStructure(entry, req.InfoLevel)
			if line == "" {
				continue
			}
			if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
				return err
			}
		}
		return nil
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
	case readPathInfo:
		return nil
	default:
		return nil
	}
}

func formatInfoStructure(entry lang.StructureEntry, level int) string {
	if level <= 0 {
		return ""
	}
	kind := strings.TrimSpace(entry.Kind)
	name := strings.TrimSpace(entry.Name)
	if kind == "" || name == "" {
		return ""
	}
	base := fmt.Sprintf("%s %s", kind, name)
	if level == 1 {
		return fmt.Sprintf("%d-%d: %s", entry.StartLine, entry.EndLine, base)
	}
	sig, returns := splitSignature(entry)
	if level == 2 {
		if returns == "" {
			return fmt.Sprintf("%d-%d: %s", entry.StartLine, entry.EndLine, base)
		}
		return fmt.Sprintf("%d-%d: %s %s", entry.StartLine, entry.EndLine, base, returns)
	}
	if sig != "" {
		if strings.HasPrefix(sig, "(") {
			base += sig
		} else {
			base += " " + sig
		}
	}
	if returns != "" {
		base += " " + returns
	}
	return fmt.Sprintf("%d-%d: %s", entry.StartLine, entry.EndLine, base)
}

func splitSignature(entry lang.StructureEntry) (string, string) {
	raw := strings.TrimSpace(entry.Signature)
	if raw == "" {
		return "", ""
	}
	kindLower := strings.ToLower(strings.TrimSpace(entry.Kind))
	name := entry.Name
	lower := strings.ToLower(raw)
	if kindLower == "type" && strings.HasPrefix(lower, "type ") {
		rest := strings.TrimSpace(raw[len("type "):])
		if strings.HasPrefix(rest, name) {
			rest = strings.TrimSpace(rest[len(name):])
		}
		return rest, ""
	}

	nameIdx := strings.Index(raw, name)
	if nameIdx == -1 {
		return strings.TrimSpace(raw), ""
	}
	afterName := strings.TrimSpace(raw[nameIdx+len(name):])
	openIdx := strings.Index(afterName, "(")
	if openIdx == -1 {
		return strings.TrimSpace(afterName), ""
	}
	sig := strings.TrimSpace(afterName[openIdx:])
	closeIdx := strings.LastIndex(sig, ")")
	if closeIdx == -1 {
		return sig, ""
	}
	returns := strings.TrimSpace(sig[closeIdx+1:])
	sig = strings.TrimSpace(sig[:closeIdx+1])
	return sig, returns
}

func fileHashHex(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = file.Close()
	}()
	sum, err := hash.Sum64Reader(file)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%016x", sum), nil
}

func previewTotalPages(total int, head int, tail int) int {
	pages := 1
	for page := 1; previewPageCount(total, head, tail, page) > 0; page++ {
		pages++
	}
	return pages
}

func buildReadPathHeader(total int, ranges []lineRange, next string) string {
	out := formatOutRanges(ranges)
	if next == "" {
		return fmt.Sprintf(">lines=%d %s", total, out)
	}
	return fmt.Sprintf(">lines=%d %s next=%s", total, out, next)
}

func readPathHeaderRanges(req readPathRequest, total int) ([]lineRange, string) {
	switch req.Mode {
	case readPathHeadOnly:
		end := req.Head
		if end > total {
			end = total
		}
		return []lineRange{{Start: 1, End: end}}, ""
	case readPathTailOnly:
		start := total - req.Tail + 1
		if start < 1 {
			start = 1
		}
		return []lineRange{{Start: start, End: total}}, ""
	case readPathPreview, readPathInfo:
		pageIdx := 0
		if req.PageSet {
			pageIdx = req.Page
		}
		var ranges []lineRange
		if req.PageSet && req.Page > 0 {
			start, end := previewPageRange(total, req.Head, req.Tail, req.Page)
			if start <= end {
				ranges = []lineRange{{Start: start, End: end}}
			}
		} else {
			headStart, headEnd := previewHeadRange(total, req.Head, req.Page)
			tailStart, tailEnd := previewTailRange(total, req.Tail, req.Page)
			if headStart <= headEnd && tailStart <= tailEnd && headEnd+1 < tailStart {
				ranges = []lineRange{
					{Start: headStart, End: headEnd},
					{Start: tailStart, End: tailEnd},
				}
			} else {
				start, end := mergeRanges(headStart, headEnd, tailStart, tailEnd)
				if start <= end {
					ranges = []lineRange{{Start: start, End: end}}
				}
			}
		}
		ranges = normalizeRanges(ranges)
		if len(ranges) == 0 {
			return ranges, ""
		}
		if req.PageSet && req.Page > 0 {
			if previewPageCount(total, req.Head, req.Tail, pageIdx+1) > 0 {
				nextStart, nextEnd := previewPageRange(total, req.Head, req.Tail, pageIdx+1)
				if nextStart <= nextEnd && !rangeContained(ranges, nextStart, nextEnd) {
					return ranges, fmt.Sprintf("p:%d", pageIdx+2)
				}
			}
			return ranges, ""
		}
		if !rangesCoverAll(total, ranges) {
			return ranges, "p:2"
		}
		return ranges, ""
	default:
		return nil, ""
	}
}

func rangeContained(ranges []lineRange, start int, end int) bool {
	for _, r := range ranges {
		if start >= r.Start && end <= r.End {
			return true
		}
	}
	return false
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

type lineRange struct {
	Start int
	End   int
}

func normalizeRanges(ranges []lineRange) []lineRange {
	out := make([]lineRange, 0, len(ranges))
	for _, r := range ranges {
		if r.Start <= 0 || r.End < r.Start {
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		return out[i].End < out[j].End
	})
	merged := make([]lineRange, 0, len(out))
	for _, r := range out {
		if len(merged) == 0 {
			merged = append(merged, r)
			continue
		}
		last := &merged[len(merged)-1]
		if r.Start <= last.End+1 {
			if r.End > last.End {
				last.End = r.End
			}
			continue
		}
		merged = append(merged, r)
	}
	return merged
}

func formatOutRanges(ranges []lineRange) string {
	if len(ranges) == 0 {
		return "out=0-0"
	}
	parts := make([]string, 0, len(ranges))
	for _, r := range ranges {
		parts = append(parts, fmt.Sprintf("%d-%d", r.Start, r.End))
	}
	return "out=" + strings.Join(parts, ",")
}

func rangesCoverAll(total int, ranges []lineRange) bool {
	if total <= 0 || len(ranges) == 0 {
		return false
	}
	if len(ranges) != 1 {
		return false
	}
	return ranges[0].Start == 1 && ranges[0].End == total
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
