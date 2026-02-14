package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tiktoken "github.com/pkoukk/tiktoken-go"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/hash"
	"github.com/memkit/repodex/internal/store"
)

func TestRunReadPathModePreviewDefault(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 211)

	req := readPathRequest{
		Path: path,
		Mode: readPathPreview,
		Head: 100,
		Tail: 100,
	}
	out, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	totalTokens := fileTokenCountTest(t, root, path)
	outTokens := fileOutputTokenCountTest(t, root, path, []lineRange{
		{Start: 1, End: 100},
		{Start: 112, End: 211},
	})

	var expected strings.Builder
	writeBuilder(t, &expected, "lines211 tokens%d out1-100,112-211 tokensOut%d next=p:2\n", totalTokens, outTokens)
	appendExpectedLines(t, &expected, 1, 100)
	writeBuilder(t, &expected, "… +11 lines …\n")
	appendExpectedLines(t, &expected, 112, 211)
	if out != expected.String() {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModePreviewPagingMiddleOnly(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 211)

	req := readPathRequest{
		Path:    path,
		Mode:    readPathPreview,
		Head:    100,
		Tail:    100,
		Page:    1,
		PageSet: true,
	}
	out, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	totalTokens := fileTokenCountTest(t, root, path)
	outTokens := fileOutputTokenCountTest(t, root, path, []lineRange{{Start: 101, End: 111}})

	var expected strings.Builder
	writeBuilder(t, &expected, "lines211 tokens%d out101-111 tokensOut%d\n", totalTokens, outTokens)
	writeBuilder(t, &expected, "… +100 lines …\n")
	appendExpectedLines(t, &expected, 101, 111)
	writeBuilder(t, &expected, "… +100 lines …\n")
	if out != expected.String() {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModePreviewPagingEmpty(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 211)

	req := readPathRequest{
		Path:    path,
		Mode:    readPathPreview,
		Head:    100,
		Tail:    100,
		Page:    2,
		PageSet: true,
	}
	out, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	totalTokens := fileTokenCountTest(t, root, path)

	expected := fmt.Sprintf("lines211 tokens%d out0-0 tokensOut0\n", totalTokens)
	if out != expected {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModePreviewPagingLarge(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 600)

	req := readPathRequest{
		Path:    path,
		Mode:    readPathPreview,
		Head:    100,
		Tail:    100,
		Page:    1,
		PageSet: true,
	}
	out, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	totalTokens := fileTokenCountTest(t, root, path)
	outTokens := fileOutputTokenCountTest(t, root, path, []lineRange{{Start: 101, End: 500}})

	var expected strings.Builder
	writeBuilder(t, &expected, "lines600 tokens%d out101-500 tokensOut%d\n", totalTokens, outTokens)
	writeBuilder(t, &expected, "… +100 lines …\n")
	appendExpectedLines(t, &expected, 101, 500)
	writeBuilder(t, &expected, "… +100 lines …\n")
	if out != expected.String() {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModePreviewOverlap(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 180)

	req := readPathRequest{
		Path: path,
		Mode: readPathPreview,
		Head: 100,
		Tail: 100,
	}
	out, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	totalTokens := fileTokenCountTest(t, root, path)
	outTokens := fileOutputTokenCountTest(t, root, path, []lineRange{{Start: 1, End: 180}})

	var expected strings.Builder
	writeBuilder(t, &expected, "lines180 tokens%d out1-180 tokensOut%d\n", totalTokens, outTokens)
	appendExpectedLines(t, &expected, 1, 180)
	if out != expected.String() {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModeHeadOnly(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 180)

	req := readPathRequest{
		Path: path,
		Mode: readPathHeadOnly,
		Head: 50,
	}
	out, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	totalTokens := fileTokenCountTest(t, root, path)
	outTokens := fileOutputTokenCountTest(t, root, path, []lineRange{{Start: 1, End: 50}})

	var expected strings.Builder
	writeBuilder(t, &expected, "lines180 tokens%d out1-50 tokensOut%d\n", totalTokens, outTokens)
	appendExpectedLines(t, &expected, 1, 50)
	if out != expected.String() {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModeTailOnly(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 180)

	req := readPathRequest{
		Path: path,
		Mode: readPathTailOnly,
		Tail: 50,
	}
	out, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	totalTokens := fileTokenCountTest(t, root, path)
	outTokens := fileOutputTokenCountTest(t, root, path, []lineRange{{Start: 131, End: 180}})

	var expected strings.Builder
	writeBuilder(t, &expected, "lines180 tokens%d out131-180 tokensOut%d\n", totalTokens, outTokens)
	appendExpectedLines(t, &expected, 131, 180)
	if out != expected.String() {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModePreviewPageOneAlias(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 211)

	baseReq := readPathRequest{
		Path: path,
		Mode: readPathPreview,
		Head: 100,
		Tail: 100,
	}
	baseOut, err := captureStdout(t, func() error {
		return runReadPathMode(root, baseReq)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}

	req, handled, err := parseReadPathArgsWithRoot(root, []string{path, "p:1"})
	if err != nil {
		t.Fatalf("parse read args: %v", err)
	}
	if !handled {
		t.Fatalf("expected path read args to be handled")
	}
	pageOut, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	if pageOut != baseOut {
		t.Fatalf("expected p:1 output to match default preview")
	}
}

func TestRunReadPathModeInfoHeader(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 211)

	req, handled, err := parseReadPathArgsWithRoot(root, []string{path, "info"})
	if err != nil {
		t.Fatalf("parse read args: %v", err)
	}
	if !handled {
		t.Fatalf("expected path read args to be handled")
	}
	if req.Mode != readPathInfo {
		t.Fatalf("expected info mode")
	}
	out, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	tokens := fileTokenCountTest(t, root, path)
	want := fmt.Sprintf("lines211 tokens%d pages2\n", tokens)
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModeInfoStructure(t *testing.T) {
	root := t.TempDir()
	path := "sample.go"
	content := strings.Join([]string{
		"package sample",
		"",
		"type Foo struct {",
		"\tA int",
		"}",
		"",
		"func Bar(x int) error {",
		"\treturn nil",
		"}",
	}, "\n")
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	userCfg := config.UserConfig{
		Profiles:                []string{"go"},
		EnableFileHashInHeaders: true,
	}
	if err := config.SaveUserConfig(store.ConfigPath(root), userCfg); err != nil {
		t.Fatalf("save config: %v", err)
	}
	hashHex := fileHashHexTest(t, root, path)

	req, handled, err := parseReadPathArgsWithRoot(root, []string{path, "info"})
	if err != nil {
		t.Fatalf("parse read args: %v", err)
	}
	if !handled {
		t.Fatalf("expected path read args to be handled")
	}
	if req.Mode != readPathInfo {
		t.Fatalf("expected info mode")
	}
	out, err := captureStdout(t, func() error {
		return runReadPathMode(root, req)
	})
	if err != nil {
		t.Fatalf("run read path: %v", err)
	}
	tokens := fileTokenCountTest(t, root, path)
	want := fmt.Sprintf("lines9 tokens%d %s pages1\n3-5 type Foo struct A int\n7-9 func Bar x int error\n", tokens, hashHex)
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestParseReadPathArgsRejectsInfoLevel(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 1)

	_, handled, err := parseReadPathArgsWithRoot(root, []string{path, "info:2"})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !handled {
		t.Fatalf("expected path read args to be handled")
	}
}

func TestParseReadPathArgsRangeSafety(t *testing.T) {
	root := t.TempDir()
	_, handled, err := parseReadPathArgsWithRoot(root, []string{"1-50", "sample.txt"})
	if err != nil {
		t.Fatalf("parse read args: %v", err)
	}
	if handled {
		t.Fatalf("expected range-first fetch to skip path read mode")
	}
}

func TestParseReadPathArgsTailAliasFirst(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	writeLineFile(t, root, path, 20)

	req, handled, err := parseReadPathArgsWithRoot(root, []string{"-40", path})
	if err != nil {
		t.Fatalf("parse read args: %v", err)
	}
	if !handled {
		t.Fatalf("expected path read args to be handled")
	}
	if req.Path != path {
		t.Fatalf("unexpected path: %q", req.Path)
	}
	if req.Mode != readPathTailOnly || req.Tail != 40 {
		t.Fatalf("unexpected mode/tail: mode=%v tail=%d", req.Mode, req.Tail)
	}
}

func writeLineFile(t *testing.T, root, path string, total int) {
	t.Helper()
	lines := make([]string, 0, total)
	for i := 1; i <= total; i++ {
		lines = append(lines, fmt.Sprintf("line%d", i))
	}
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func appendExpectedLines(t *testing.T, builder *strings.Builder, start int, end int) {
	t.Helper()
	for i := start; i <= end; i++ {
		writeBuilder(t, builder, "%s\n", formatLineWithSeparator(i, fmt.Sprintf("line%d", i), " "))
	}
}

func writeBuilder(t *testing.T, builder *strings.Builder, format string, args ...any) {
	t.Helper()
	if _, err := fmt.Fprintf(builder, format, args...); err != nil {
		t.Fatalf("write expected: %v", err)
	}
}

func fileHashHexTest(t *testing.T, root string, path string) string {
	t.Helper()
	file, err := os.Open(pathJoin(root, path))
	if err != nil {
		t.Fatalf("open file: %v", err)
	}
	defer func() {
		_ = file.Close()
	}()
	sum, err := hash.Sum64Reader(file)
	if err != nil {
		t.Fatalf("hash file: %v", err)
	}
	return fmt.Sprintf("%016x", sum)
}

func fileTokenCountTest(t *testing.T, root string, path string) int {
	t.Helper()
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatalf("eval root: %v", err)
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
	count, approx, skipped, err := tokenCountForPath(rootReal, path, getTokenizer, false)
	if err != nil {
		t.Fatalf("token count: %v", err)
	}
	if skipped || approx {
		t.Fatalf("expected exact token count for %s", path)
	}
	return count
}

func fileOutputTokenCountTest(t *testing.T, root string, path string, ranges []lineRange) int {
	t.Helper()
	fullPath := pathJoin(root, path)
	var tke *tiktoken.Tiktoken
	var tkeErr error
	getTokenizer := func() (*tiktoken.Tiktoken, error) {
		if tke != nil || tkeErr != nil {
			return tke, tkeErr
		}
		tke, tkeErr = tiktoken.GetEncoding(tokenEncoding)
		return tke, tkeErr
	}
	count, approx, err := tokenCountForRanges(fullPath, ranges, getTokenizer)
	if err != nil {
		t.Fatalf("range token count: %v", err)
	}
	if approx {
		t.Fatalf("expected exact output token count for %s", path)
	}
	return count
}
