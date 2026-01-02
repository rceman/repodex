package app

import "testing"

func TestParseFilesExtsNormalization(t *testing.T) {
	exts, err := parseFilesExts(".Go, md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(exts) != 2 {
		t.Fatalf("expected 2 extensions, got %d", len(exts))
	}
	if _, ok := exts["go"]; !ok {
		t.Fatalf("expected go extension")
	}
	if _, ok := exts["md"]; !ok {
		t.Fatalf("expected md extension")
	}
}

func TestParseFilesExtsEmpty(t *testing.T) {
	if _, err := parseFilesExts(" , "); err == nil {
		t.Fatalf("expected error")
	}
}

func TestFilterIndexedPathsWithGlob(t *testing.T) {
	paths := []string{
		"internal/app/app.go",
		"cmd/repodex/main.go",
		"README.md",
	}
	exts, err := parseFilesExts("go")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	filtered, err := filterIndexedPaths(paths, exts, "internal/**/*.go", 0)
	if err != nil {
		t.Fatalf("filter failed: %v", err)
	}
	if len(filtered) != 1 || filtered[0] != "internal/app/app.go" {
		t.Fatalf("unexpected filtered result: %v", filtered)
	}
	filtered, err = filterIndexedPaths(paths, exts, "cmd/**", 0)
	if err != nil {
		t.Fatalf("filter failed: %v", err)
	}
	if len(filtered) != 1 || filtered[0] != "cmd/repodex/main.go" {
		t.Fatalf("unexpected filtered result: %v", filtered)
	}
}

func TestFilterIndexedPathsSortingAndLimit(t *testing.T) {
	paths := []string{"b.go", "a.go", "c.go"}
	filtered, err := filterIndexedPaths(paths, nil, "", 2)
	if err != nil {
		t.Fatalf("filter failed: %v", err)
	}
	if len(filtered) != 2 {
		t.Fatalf("expected 2 results, got %d", len(filtered))
	}
	if filtered[0] != "a.go" || filtered[1] != "b.go" {
		t.Fatalf("unexpected order: %v", filtered)
	}
}

func TestFilterIndexedPathsExtExcludesNoExt(t *testing.T) {
	paths := []string{"README", "README.md"}
	exts, err := parseFilesExts("md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	filtered, err := filterIndexedPaths(paths, exts, "", 0)
	if err != nil {
		t.Fatalf("filter failed: %v", err)
	}
	if len(filtered) != 1 || filtered[0] != "README.md" {
		t.Fatalf("unexpected filtered result: %v", filtered)
	}
}
