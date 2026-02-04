package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/memkit/repodex/internal/index"
)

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
	filtered, err := filterIndexedPaths(paths, exts, "internal/**/*.go")
	if err != nil {
		t.Fatalf("filter failed: %v", err)
	}
	if len(filtered) != 1 || filtered[0] != "internal/app/app.go" {
		t.Fatalf("unexpected filtered result: %v", filtered)
	}
	filtered, err = filterIndexedPaths(paths, exts, "cmd/**")
	if err != nil {
		t.Fatalf("filter failed: %v", err)
	}
	if len(filtered) != 1 || filtered[0] != "cmd/repodex/main.go" {
		t.Fatalf("unexpected filtered result: %v", filtered)
	}
}

func TestFilterIndexedPathsKeepsMatches(t *testing.T) {
	paths := []string{"b.go", "a.go", "c.go"}
	filtered, err := filterIndexedPaths(paths, nil, "")
	if err != nil {
		t.Fatalf("filter failed: %v", err)
	}
	if len(filtered) != 3 {
		t.Fatalf("expected 3 results, got %d", len(filtered))
	}
}

func TestFilterIndexedPathsExtExcludesNoExt(t *testing.T) {
	paths := []string{"README", "README.md"}
	exts, err := parseFilesExts("md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	filtered, err := filterIndexedPaths(paths, exts, "")
	if err != nil {
		t.Fatalf("filter failed: %v", err)
	}
	if len(filtered) != 1 || filtered[0] != "README.md" {
		t.Fatalf("unexpected filtered result: %v", filtered)
	}
}

func TestExpandFilesGlobDir(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "internal", "profile")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	out, err := expandFilesGlob(root, "internal/profile")
	if err != nil {
		t.Fatalf("expand glob: %v", err)
	}
	if out != "internal/profile/**" {
		t.Fatalf("unexpected glob %q", out)
	}
}

func TestExpandFilesGlobFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "readme.md")
	if err := os.WriteFile(path, []byte("ok"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	out, err := expandFilesGlob(root, "readme.md")
	if err != nil {
		t.Fatalf("expand glob: %v", err)
	}
	if out != "readme.md" {
		t.Fatalf("unexpected glob %q", out)
	}
}

func TestRunFilesWithLinesAndDirGlob(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "dir/a.go"},
		{FileID: 2, Path: "dir/b.go"},
	}
	chunks := []index.ChunkEntry{
		{ChunkID: 1, FileID: 1, Path: "dir/a.go", StartLine: 1, EndLine: 10},
		{ChunkID: 2, FileID: 1, Path: "dir/a.go", StartLine: 11, EndLine: 20},
		{ChunkID: 3, FileID: 2, Path: "dir/b.go", StartLine: 1, EndLine: 5},
	}
	if err := index.Serialize(root, files, chunks, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize: %v", err)
	}
	out, err := captureStdout(t, func() error {
		return runFiles(root, "dir", "", false, false, true)
	})
	if err != nil {
		t.Fatalf("run files: %v", err)
	}
	expected := "INDEX\n5 dir/b.go\n20 dir/a.go\n"
	if out != expected {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFilesDefaultNoLines(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "dir/a.go"},
		{FileID: 2, Path: "dir/b.go"},
	}
	chunks := []index.ChunkEntry{
		{ChunkID: 1, FileID: 1, Path: "dir/a.go", StartLine: 1, EndLine: 10},
		{ChunkID: 2, FileID: 2, Path: "dir/b.go", StartLine: 1, EndLine: 5},
	}
	if err := index.Serialize(root, files, chunks, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize: %v", err)
	}
	out, err := captureStdout(t, func() error {
		return runFiles(root, "dir", "", false, false, false)
	})
	if err != nil {
		t.Fatalf("run files: %v", err)
	}
	expected := "INDEX\ndir/a.go\ndir/b.go\n"
	if out != expected {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFilesTreeDefault(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dir", "sub"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "dir", "a.go"), []byte("a\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "dir", "sub", "b.go"), []byte("b\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "c.go"), []byte("c\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "dir/a.go"},
		{FileID: 2, Path: "dir/sub/b.go"},
		{FileID: 3, Path: "c.go"},
	}
	chunks := []index.ChunkEntry{
		{ChunkID: 1, FileID: 1, Path: "dir/a.go", StartLine: 1, EndLine: 20},
		{ChunkID: 2, FileID: 2, Path: "dir/sub/b.go", StartLine: 1, EndLine: 5},
		{ChunkID: 3, FileID: 3, Path: "c.go", StartLine: 1, EndLine: 3},
	}
	if err := index.Serialize(root, files, chunks, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize: %v", err)
	}
	out, err := captureStdout(t, func() error {
		return runFiles(root, "", "", false, true, false)
	})
	if err != nil {
		t.Fatalf("run files: %v", err)
	}
	expected := "DOTS:DEPTH FOLDER\n. dir\n.. sub\nb.go\na.go\nc.go\n"
	if out != expected {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFilesGroupsOtherEntries(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("other.txt\n"), 0o644); err != nil {
		t.Fatalf("write gitignore: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "other.txt"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatalf("write other: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "dir/a.go"},
		{FileID: 2, Path: "dir/b.go"},
	}
	chunks := []index.ChunkEntry{
		{ChunkID: 1, FileID: 1, Path: "dir/a.go", StartLine: 1, EndLine: 20},
		{ChunkID: 2, FileID: 2, Path: "dir/b.go", StartLine: 1, EndLine: 5},
	}
	if err := index.Serialize(root, files, chunks, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize: %v", err)
	}
	out, err := captureStdout(t, func() error {
		return runFiles(root, "", "", false, false, false)
	})
	if err != nil {
		t.Fatalf("run files: %v", err)
	}
	expected := "INDEX\ndir/a.go\ndir/b.go\n"
	if out != expected {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFilesHonorsGitignoreNestedMatch(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "reposcout", "__pycache__"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("__pycache__\n"), 0o644); err != nil {
		t.Fatalf("write gitignore: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "reposcout", "__pycache__", "mod.pyc"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write cache: %v", err)
	}
	if err := index.Serialize(root, nil, nil, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize: %v", err)
	}
	out, err := captureStdout(t, func() error {
		return runFiles(root, "", "", false, false, false)
	})
	if err != nil {
		t.Fatalf("run files: %v", err)
	}
	if out != "" {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFilesDirectOutOfScope(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.md"), []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatalf("write note: %v", err)
	}
	if err := index.Serialize(root, nil, nil, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize: %v", err)
	}
	out, err := captureStdout(t, func() error {
		return runFiles(root, "note.md", "", false, false, false)
	})
	if err != nil {
		t.Fatalf("run files: %v", err)
	}
	expected := "OTHER\nnote.md\n"
	if out != expected {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunFilesFallbackNameMatch(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "nested"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "dir", "task.md"), []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatalf("write indexed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "nested", "task.md"), []byte("one\n"), 0o644); err != nil {
		t.Fatalf("write other: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "dir/task.md"},
	}
	chunks := []index.ChunkEntry{
		{ChunkID: 1, FileID: 1, Path: "dir/task.md", StartLine: 1, EndLine: 3},
	}
	if err := index.Serialize(root, files, chunks, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize: %v", err)
	}
	out, err := captureStdout(t, func() error {
		return runFiles(root, "task.md", "", false, false, false)
	})
	if err != nil {
		t.Fatalf("run files: %v", err)
	}
	expected := "INDEX\ndir/task.md\nOTHER\nnested/task.md\n"
	if out != expected {
		t.Fatalf("unexpected output: %q", out)
	}
}
