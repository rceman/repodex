package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestParseImplicitFetchArgsSingleLine(t *testing.T) {
	req, handled, err := parseImplicitFetchArgs([]string{"10", "internal/app/app.go"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if !handled {
		t.Fatalf("expected implicit fetch routing")
	}
	if req.Start != 10 || req.End != 10 {
		t.Fatalf("unexpected range %d-%d", req.Start, req.End)
	}
	if req.Path != "internal/app/app.go" {
		t.Fatalf("unexpected path %q", req.Path)
	}
	if req.JSONOut {
		t.Fatalf("unexpected json output flag")
	}
}

func TestParseImplicitFetchArgsRange(t *testing.T) {
	req, handled, err := parseImplicitFetchArgs([]string{"10-20", "internal/app/app.go"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if !handled {
		t.Fatalf("expected implicit fetch routing")
	}
	if req.Start != 10 || req.End != 20 {
		t.Fatalf("unexpected range %d-%d", req.Start, req.End)
	}
	if req.JSONOut {
		t.Fatalf("unexpected json output flag")
	}
}

func TestParseImplicitFetchArgsJSONFlag(t *testing.T) {
	req, handled, err := parseImplicitFetchArgs([]string{"10-20", "internal/app/app.go", "--json"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if !handled {
		t.Fatalf("expected implicit fetch routing")
	}
	if !req.JSONOut {
		t.Fatalf("expected json output flag")
	}
}

func TestParseImplicitFetchArgsUnknownFlag(t *testing.T) {
	_, handled, err := parseImplicitFetchArgs([]string{"10-20", "internal/app/app.go", "--nope"})
	if !handled {
		t.Fatalf("expected implicit fetch handling")
	}
	if err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("expected unknown flag error, got %v", err)
	}
}

func TestParseImplicitFetchArgsExplicitCommand(t *testing.T) {
	_, handled, err := parseImplicitFetchArgs([]string{"sync"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if handled {
		t.Fatalf("expected explicit command to skip implicit fetch")
	}
}

func TestParseImplicitFetchArgsMissingPath(t *testing.T) {
	_, handled, err := parseImplicitFetchArgs([]string{"10"})
	if !handled {
		t.Fatalf("expected implicit fetch handling")
	}
	if err == nil || !strings.Contains(err.Error(), "missing path") {
		t.Fatalf("expected missing path error, got %v", err)
	}
}

func TestParseImplicitFetchArgsInvalidRange(t *testing.T) {
	_, handled, err := parseImplicitFetchArgs([]string{"10-5", "file.go"})
	if !handled {
		t.Fatalf("expected implicit fetch handling")
	}
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestRunFetchRangeMissingFile(t *testing.T) {
	root := t.TempDir()
	req := implicitFetchRequest{Path: "missing.go", Start: 10, End: 10}
	err := runFetchRange(root, req)
	if err == nil {
		t.Fatalf("expected error")
	}
	if err.Error() != "file not found: missing.go" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunFetchRangePlainOutput(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	content := "first\nsecond\nthird\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 2, End: 3}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		t.Fatalf("run fetch: %v", err)
	}
	if out != "2:second\n3:third\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFetchRangePlainOutputPadding(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	lines := make([]string, 0, 12)
	for i := 1; i <= 12; i++ {
		lines = append(lines, fmt.Sprintf("line%d", i))
	}
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 2, End: 12}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		t.Fatalf("run fetch: %v", err)
	}
	if out != " 2:line2\n 3:line3\n 4:line4\n 5:line5\n 6:line6\n 7:line7\n 8:line8\n 9:line9\n10:line10\n11:line11\n12:line12\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFetchRangePlainOutputSingleLine(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	content := "first\nsecond\nthird\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 2, End: 2}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		t.Fatalf("run fetch: %v", err)
	}
	if out != "second\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFetchRangeJSONOutput(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	content := "first\nsecond\nthird\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 1, End: 2, JSONOut: true}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		t.Fatalf("run fetch: %v", err)
	}
	var got []fileRangeResult
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("unexpected result count %d", len(got))
	}
	if got[0].Lines[0] != "1:first" || got[0].Lines[1] != "2:second" {
		t.Fatalf("unexpected lines: %#v", got[0].Lines)
	}
}

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w
	readCh := make(chan []byte, 1)
	readErrCh := make(chan error, 1)
	go func() {
		data, readErr := io.ReadAll(r)
		if readErr != nil {
			readErrCh <- readErr
			return
		}
		readCh <- data
	}()

	runErr := fn()
	_ = w.Close()
	os.Stdout = old
	data := <-readCh
	_ = r.Close()
	select {
	case readErr := <-readErrCh:
		return "", readErr
	default:
	}
	return string(data), runErr
}

func pathJoin(root, rel string) string {
	return root + string(os.PathSeparator) + rel
}
