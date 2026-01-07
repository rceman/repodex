package app

import (
	"os"
	"strings"
	"testing"
)

func TestRunSymbolFindsEnclosingEntry(t *testing.T) {
	root := t.TempDir()
	path := "sample.go"
	content := strings.Join([]string{
		"package sample",
		"",
		"type Foo struct {",
		"\tA int",
		"}",
		"",
		"func Bar() string {",
		"\treturn \"ok\"",
		"}",
	}, "\n")
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	out, err := captureStdout(t, func() error {
		return runSymbol(root, path, 8)
	})
	if err != nil {
		t.Fatalf("run symbol: %v", err)
	}
	want := "7 func Bar() string {\n8 \treturn \"ok\"\n9 }\n"
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunSymbolNoEntry(t *testing.T) {
	root := t.TempDir()
	path := "sample.go"
	content := strings.Join([]string{
		"package sample",
		"",
		"type Foo struct {",
		"\tA int",
		"}",
	}, "\n")
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	out, err := captureStdout(t, func() error {
		return runSymbol(root, path, 2)
	})
	if err != nil {
		t.Fatalf("run symbol: %v", err)
	}
	if out != "line no symbol\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}
