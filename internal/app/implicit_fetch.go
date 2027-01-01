package app

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	tiktoken "github.com/pkoukk/tiktoken-go"

	"github.com/memkit/repodex/internal/fetch"
)

type implicitFetchRequest struct {
	Path    string
	Start   int
	End     int
	JSONOut bool
}

type fileRangeResult struct {
	Path         string   `json:"path"`
	StartLine    uint32   `json:"start_line"`
	EndLine      uint32   `json:"end_line"`
	ReturnedFrom uint32   `json:"returned_from"`
	ReturnedTo   uint32   `json:"returned_to"`
	Lines        []string `json:"lines"`
	Capped       bool     `json:"capped,omitempty"`
	RequestedTo  uint32   `json:"requested_to,omitempty"`
}

const maxFetchRangeLines = 150

func parseImplicitFetchArgs(args []string) (implicitFetchRequest, bool, error) {
	if len(args) == 0 {
		return implicitFetchRequest{}, false, nil
	}
	if isExplicitCommand(args[0]) {
		return implicitFetchRequest{}, false, nil
	}
	start, end, ok, err := parseLineRange(args[0])
	if !ok {
		return implicitFetchRequest{}, false, nil
	}
	if err != nil {
		return implicitFetchRequest{}, true, err
	}
	if len(args) < 2 {
		return implicitFetchRequest{}, true, fmt.Errorf("missing path")
	}
	if len(args) > 3 {
		return implicitFetchRequest{}, true, fmt.Errorf("unexpected argument %s", args[2])
	}
	jsonOut := false
	if len(args) == 3 {
		if args[2] != "--json" {
			return implicitFetchRequest{}, true, fmt.Errorf("unknown flag %s", args[2])
		}
		jsonOut = true
	}
	return implicitFetchRequest{Path: args[1], Start: start, End: end, JSONOut: jsonOut}, true, nil
}

func isExplicitCommand(cmd string) bool {
	switch cmd {
	case "q", "search", "grep", "sync", "update", "scan", "init", "status", "rules", "index", "version", "files", "list", "structure", "map", "hash", "etag", "symbol", "tokens", "popularity", "pop", "hot":
		return true
	default:
		return false
	}
}

func parseLineRange(raw string) (int, int, bool, error) {
	if raw == "" {
		return 0, 0, false, nil
	}
	if strings.Contains(raw, "-") {
		parts := strings.Split(raw, "-")
		if len(parts) != 2 || !isDigits(parts[0]) || !isDigits(parts[1]) {
			return 0, 0, false, nil
		}
		start, err := strconv.Atoi(parts[0])
		if err != nil {
			return 0, 0, true, fmt.Errorf("invalid line range %s", raw)
		}
		end, err := strconv.Atoi(parts[1])
		if err != nil {
			return 0, 0, true, fmt.Errorf("invalid line range %s", raw)
		}
		if start <= 0 || end < start {
			return 0, 0, true, fmt.Errorf("invalid line range %s", raw)
		}
		return start, end, true, nil
	}
	if !isDigits(raw) {
		return 0, 0, false, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, 0, true, fmt.Errorf("invalid line number %s", raw)
	}
	if val <= 0 {
		return 0, 0, true, fmt.Errorf("invalid line number %s", raw)
	}
	return val, val, true, nil
}

func isDigits(raw string) bool {
	if raw == "" {
		return false
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func runFetchRange(root string, req implicitFetchRequest) error {
	return runFetchRangeWithCap(root, req, 0)
}

func runFetchRangeWithCap(root string, req implicitFetchRequest, requestedTo uint32) error {
	lines, err := readFileLines(root, req.Path)
	if err != nil {
		return err
	}
	if req.End-req.Start+1 > maxFetchRangeLines {
		return runFetchRangeCapped(root, req, lines)
	}
	if err := validateRange(lines, req.Start, req.End); err != nil {
		if strings.HasPrefix(err.Error(), "range out of bounds") {
			return handleRangeOutOfBounds(root, req, lines)
		}
		return err
	}
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	result := fileRangeResult{
		Path:      req.Path,
		StartLine: uint32(req.Start),
		EndLine:   uint32(req.End),
	}
	result.ReturnedFrom = uint32(req.Start)
	result.ReturnedTo = uint32(req.End)
	if requestedTo > 0 {
		result.Capped = true
		result.RequestedTo = requestedTo
	}
	result.Lines = formatRangeLines(lines, req.Start, req.End, cfg.LinesSeparator, req.JSONOut)
	tokenCount, err := tokenCountForImplicitRange(root, req.Path, req.Start, req.End)
	if err != nil {
		return err
	}

	if req.JSONOut {
		enc := json.NewEncoder(os.Stdout)
		return enc.Encode([]fileRangeResult{result})
	}
	if cfg.EnableETagInHeaders {
		etag := computeRangeETag(req.Path, req.Start, req.End, result.Lines)
		if _, err := fmt.Fprintf(os.Stdout, ">etag=%s lines%d token%d\n", etag, len(lines), tokenCount); err != nil {
			return err
		}
	} else {
		if _, err := fmt.Fprintf(os.Stdout, "lines%d token%d\n", len(lines), tokenCount); err != nil {
			return err
		}
	}
	for _, line := range result.Lines {
		if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
			return err
		}
	}
	recordHotAccess(root, req.Path, hotEventRead)
	return nil
}

func runFetchRangeCapped(root string, req implicitFetchRequest, lines []string) error {
	start := req.Start
	if start < 1 {
		start = 1
	}
	desiredEnd := req.End
	cappedEnd := start + maxFetchRangeLines - 1
	if cappedEnd > desiredEnd {
		cappedEnd = desiredEnd
	}
	if len(lines) > 0 && cappedEnd > len(lines) {
		cappedEnd = len(lines)
	}
	capped := req
	capped.Start = start
	capped.End = cappedEnd
	// Machine consumers must never see plaintext mixed into stdout: the cap
	// notice goes to stderr, and JSON output carries capped/requested_to.
	if _, err := fmt.Fprintf(os.Stderr, "range capped to %d\n", maxFetchRangeLines); err != nil {
		return err
	}
	return runFetchRangeWithCap(root, capped, uint32(desiredEnd))
}

func handleRangeOutOfBounds(root string, req implicitFetchRequest, lines []string) error {
	if len(lines) == 0 {
		return fmt.Errorf("range out of bounds %d-%d", req.Start, req.End)
	}
	start := req.Start
	if start < 1 {
		start = 1
	}
	if start > len(lines) {
		return fmt.Errorf("range out of bounds %d-%d", req.Start, req.End)
	}
	effectiveSpan := len(lines) - start + 1
	if effectiveSpan <= maxFetchRangeLines {
		cfg, err := loadRuntimeConfig(root)
		if err != nil {
			return err
		}
		if req.JSONOut {
			result := fileRangeResult{
				Path:         req.Path,
				StartLine:    uint32(start),
				EndLine:      uint32(len(lines)),
				ReturnedFrom: uint32(start),
				ReturnedTo:   uint32(len(lines)),
				Lines:        formatRangeLines(lines, start, len(lines), cfg.LinesSeparator, true),
			}
			enc := json.NewEncoder(os.Stdout)
			return enc.Encode([]fileRangeResult{result})
		}
		formatted := formatRangeLines(lines, start, len(lines), cfg.LinesSeparator, false)
		tokenCount, err := tokenCountForImplicitRange(root, req.Path, start, len(lines))
		if err != nil {
			return err
		}
		if cfg.EnableETagInHeaders {
			etag := computeRangeETag(req.Path, start, len(lines), formatted)
			if _, err := fmt.Fprintf(os.Stdout, ">etag=%s lines%d token%d\n", etag, len(lines), tokenCount); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintf(os.Stdout, "lines%d token%d\n", len(lines), tokenCount); err != nil {
				return err
			}
		}
		for _, line := range formatted {
			if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
				return err
			}
		}
		return nil
	}
	_, err := fmt.Fprintf(os.Stdout, "run `reposuite dex <path>`; range>%d\n", maxFetchRangeLines)
	return err
}

func tokenCountForImplicitRange(root string, path string, start int, end int) (int, error) {
	fullPath, err := fetch.ResolvePath(root, path)
	if err != nil {
		return 0, err
	}
	var tke *tiktoken.Tiktoken
	var tkeErr error
	getTokenizer := func() (*tiktoken.Tiktoken, error) {
		if tke != nil || tkeErr != nil {
			return tke, tkeErr
		}
		tke, tkeErr = tiktoken.GetEncoding(tokenEncoding)
		return tke, tkeErr
	}
	count, _, err := tokenCountForRanges(fullPath, []lineRange{{Start: start, End: end}}, getTokenizer)
	if err != nil {
		return 0, err
	}
	return count, nil
}
