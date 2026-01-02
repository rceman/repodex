package app

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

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
}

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
	case "q", "search", "fetch", "sync", "scan", "init", "serve", "status", "index", "version", "files", "list", "structure", "map":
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
	if req.Start <= 0 || req.End < req.Start {
		return fmt.Errorf("invalid line range %d-%d", req.Start, req.End)
	}
	fullPath, err := fetch.ResolvePath(root, req.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file not found: %s", req.Path)
		}
		return err
	}
	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file not found: %s", req.Path)
		}
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("file not found: %s", req.Path)
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file not found: %s", req.Path)
		}
		return err
	}

	text := string(data)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	text = strings.TrimRight(text, "\n")

	var lines []string
	if text != "" {
		lines = strings.Split(text, "\n")
	}

	result := fileRangeResult{
		Path:      req.Path,
		StartLine: uint32(req.Start),
		EndLine:   uint32(req.End),
	}

	if len(lines) == 0 || req.Start > len(lines) {
		result.ReturnedFrom = 0
		result.ReturnedTo = 0
		result.Lines = []string{}
	} else {
		returnedTo := req.End
		if returnedTo > len(lines) {
			returnedTo = len(lines)
		}
		result.ReturnedFrom = uint32(req.Start)
		result.ReturnedTo = uint32(returnedTo)
		formatted := make([]string, 0, returnedTo-req.Start+1)
		width := 0
		if !req.JSONOut && req.Start != req.End {
			width = len(strconv.Itoa(returnedTo))
		}
		for i := req.Start; i <= returnedTo; i++ {
			if !req.JSONOut && req.Start == req.End {
				formatted = append(formatted, lines[i-1])
			} else {
				if req.JSONOut || width == 0 {
					formatted = append(formatted, fmt.Sprintf("%d:%s", i, lines[i-1]))
				} else {
					formatted = append(formatted, fmt.Sprintf("%*d:%s", width, i, lines[i-1]))
				}
			}
		}
		result.Lines = formatted
	}

	if req.JSONOut {
		enc := json.NewEncoder(os.Stdout)
		return enc.Encode([]fileRangeResult{result})
	}
	for _, line := range result.Lines {
		if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
			return err
		}
	}
	return nil
}
