package app

import (
	"fmt"
	"os"
	"strings"
	"testing"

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

	var expected strings.Builder
	writeBuilder(t, &expected, ">lines=211 out=1-100,112-211 next=p:2\n")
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

	var expected strings.Builder
	writeBuilder(t, &expected, ">lines=211 out=101-111\n")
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

	expected := ">lines=211 out=0-0\n"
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

	var expected strings.Builder
	writeBuilder(t, &expected, ">lines=600 out=101-500\n")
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

	var expected strings.Builder
	writeBuilder(t, &expected, ">lines=180 out=1-180\n")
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

	var expected strings.Builder
	writeBuilder(t, &expected, ">lines=180 out=1-50\n")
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

	var expected strings.Builder
	writeBuilder(t, &expected, ">lines=180 out=131-180\n")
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
	hashHex := fileHashHexTest(t, root, path)
	want := fmt.Sprintf("211 %s 2\n", hashHex)
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModeInfoDefaultLevel(t *testing.T) {
	root := t.TempDir()
	path := "sample.go"
	content := strings.Join([]string{
		"package sample",
		"",
		"func Bar() error {",
		"\treturn nil",
		"}",
	}, "\n")
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	userCfg := config.UserConfig{
		Profiles:             []string{"go"},
		DefaultPathInfoLevel: 2,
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
	want := fmt.Sprintf("5 %s 1\n3-5: func Bar error\n", hashHex)
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModeInfoLevels(t *testing.T) {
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
	hashHex := fileHashHexTest(t, root, path)

	cases := []struct {
		level string
		want  string
	}{
		{
			level: "info:1",
			want:  fmt.Sprintf("9 %s 1\n3-5: type Foo\n7-9: func Bar\n", hashHex),
		},
		{
			level: "info:2",
			want:  fmt.Sprintf("9 %s 1\n3-5: type Foo\n7-9: func Bar error\n", hashHex),
		},
		{
			level: "info:3",
			want:  fmt.Sprintf("9 %s 1\n3-5: type Foo struct { A int }\n7-9: func Bar(x int) error\n", hashHex),
		},
	}
	for _, tc := range cases {
		req, handled, err := parseReadPathArgsWithRoot(root, []string{path, tc.level})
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
		if out != tc.want {
			t.Fatalf("unexpected output: %q", out)
		}
	}
}

func TestRunReadPathModeInfoLevelsUnsupportedFile(t *testing.T) {
	root := t.TempDir()
	path := "sample.md"
	writeLineFile(t, root, path, 12)
	hashHex := fileHashHexTest(t, root, path)

	req, handled, err := parseReadPathArgsWithRoot(root, []string{path, "info:2"})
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
	want := fmt.Sprintf("12 %s 1\n", hashHex)
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunReadPathModeInfoLevelsPHP(t *testing.T) {
	root := t.TempDir()
	path := "sample.php"
	content := strings.Join([]string{
		"<?php",
		"",
		"class Foo {",
		"\tpublic function DoIt(int $x): string {",
		"\t\treturn \"x\";",
		"\t}",
		"}",
		"",
		"function bar(): int {",
		"\treturn 1;",
		"}",
	}, "\n")
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	hashHex := fileHashHexTest(t, root, path)

	cases := []struct {
		level string
		want  string
	}{
		{
			level: "info:1",
			want:  fmt.Sprintf("11 %s 1\n3-7: class Foo\n4-6: method DoIt\n9-11: func bar\n", hashHex),
		},
		{
			level: "info:2",
			want:  fmt.Sprintf("11 %s 1\n3-7: class Foo\n4-6: method DoIt : string\n9-11: func bar : int\n", hashHex),
		},
		{
			level: "info:3",
			want:  fmt.Sprintf("11 %s 1\n3-7: class Foo\n4-6: method DoIt(int $x) : string\n9-11: func bar() : int\n", hashHex),
		},
	}
	for _, tc := range cases {
		req, handled, err := parseReadPathArgsWithRoot(root, []string{path, tc.level})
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
		if out != tc.want {
			t.Fatalf("unexpected output: %q", out)
		}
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
		writeBuilder(t, builder, "%d:line%d\n", i, i)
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
