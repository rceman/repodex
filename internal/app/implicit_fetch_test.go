package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/store"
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

func TestParseImplicitFetchArgsExplicitPopularityCommand(t *testing.T) {
	_, handled, err := parseImplicitFetchArgs([]string{"pop"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if handled {
		t.Fatalf("expected explicit command to skip implicit fetch")
	}
}

func TestParseImplicitFetchArgsExplicitHotCommand(t *testing.T) {
	_, handled, err := parseImplicitFetchArgs([]string{"hot"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if handled {
		t.Fatalf("expected explicit command to skip implicit fetch")
	}
}

func TestParseImplicitFetchArgsExplicitGrepCommand(t *testing.T) {
	_, handled, err := parseImplicitFetchArgs([]string{"grep", "needle"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if handled {
		t.Fatalf("expected grep command to skip implicit fetch")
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
	if err.Error() != "file not found" {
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
	lines := []string{"first", "second", "third"}
	formatted := formatRangeLines(lines, 2, 3, " ", false)
	tokens := rangeTokenCountTest(t, root, path, 2, 3)
	want := fmt.Sprintf("lines3 token%d\n", tokens) + formatFragment(formatted)
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFetchRangePlainOutputWithETag(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	content := "first\nsecond\nthird\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	userCfg := config.UserConfig{
		Profiles:            []string{"go"},
		EnableETagInHeaders: true,
	}
	if err := config.SaveUserConfig(store.ConfigPath(root), userCfg); err != nil {
		t.Fatalf("save config: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 2, End: 3}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		t.Fatalf("run fetch: %v", err)
	}
	lines := []string{"first", "second", "third"}
	formatted := formatRangeLines(lines, 2, 3, " ", false)
	tokens := rangeTokenCountTest(t, root, path, 2, 3)
	want := fmt.Sprintf(">etag=%s lines3 token%d\n", computeRangeETag(path, 2, 3, formatted), tokens) + formatFragment(formatted)
	if out != want {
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
	formatted := formatRangeLines(lines, 2, 12, " ", false)
	tokens := rangeTokenCountTest(t, root, path, 2, 12)
	want := fmt.Sprintf("lines12 token%d\n", tokens) + formatFragment(formatted)
	if out != want {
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
	lines := []string{"first", "second", "third"}
	formatted := formatRangeLines(lines, 2, 2, " ", false)
	tokens := rangeTokenCountTest(t, root, path, 2, 2)
	want := fmt.Sprintf("lines3 token%d\n", tokens) + formatFragment(formatted)
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFetchRangeOutOfBounds(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	content := "first\nsecond\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 3, End: 3}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		if err.Error() != "range out of bounds 3-3" {
			t.Fatalf("run fetch: %v", err)
		}
		return
	}
	t.Fatalf("expected error, got output: %q", out)
}

func TestRunFetchRangeOutOfBoundsFallbackWithToken(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	content := "first\nsecond\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 1, End: 3}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		t.Fatalf("run fetch: %v", err)
	}
	lines := []string{"first", "second"}
	formatted := formatRangeLines(lines, 1, 2, " ", false)
	tokens := rangeTokenCountTest(t, root, path, 1, 2)
	want := fmt.Sprintf("lines2 token%d\n", tokens) + formatFragment(formatted)
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFetchRangeOutOfBoundsLarge(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	content := "first\nsecond\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 1, End: 250}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		t.Fatalf("run fetch: %v", err)
	}
	lines := []string{"first", "second"}
	formatted := formatRangeLines(lines, 1, 2, " ", false)
	tokens := rangeTokenCountTest(t, root, path, 1, 2)
	want := fmt.Sprintf("range capped to %d\nlines2 token%d\n", maxFetchRangeLines, tokens) + formatFragment(formatted)
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFetchRangeOutOfBoundsLargeStaysRange150ForBigFile(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	lines := make([]string, 0, 500)
	for i := 1; i <= 500; i++ {
		lines = append(lines, fmt.Sprintf("line%d", i))
	}
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 1, End: 1000}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		t.Fatalf("run fetch: %v", err)
	}
	if !strings.HasPrefix(out, fmt.Sprintf("range capped to %d\n", maxFetchRangeLines)) {
		t.Fatalf("unexpected cap header: %q", out)
	}
	if !strings.Contains(out, "\n1 line1\n") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFetchRangeCapsRangeOver150(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	lines := make([]string, 0, 244)
	for i := 1; i <= 244; i++ {
		lines = append(lines, fmt.Sprintf("line%d", i))
	}
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	req := implicitFetchRequest{Path: path, Start: 1, End: 280}
	out, err := captureStdout(t, func() error {
		return runFetchRange(root, req)
	})
	if err != nil {
		t.Fatalf("run fetch: %v", err)
	}
	if !strings.HasPrefix(out, fmt.Sprintf("range capped to %d\n", maxFetchRangeLines)) {
		t.Fatalf("unexpected cap header: %q", out)
	}
	if !strings.Contains(out, "150 line150\n") {
		t.Fatalf("expected capped output through line 150, got: %q", out)
	}
	if strings.Contains(out, "151 line151\n") {
		t.Fatalf("expected line 151 to be omitted in capped output")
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
	if got[0].Lines[0] != "1 first" || got[0].Lines[1] != "2 second" {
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

func rangeTokenCountTest(t *testing.T, root string, path string, start int, end int) int {
	t.Helper()
	count, err := tokenCountForImplicitRange(root, path, start, end)
	if err != nil {
		t.Fatalf("token count: %v", err)
	}
	return count
}
