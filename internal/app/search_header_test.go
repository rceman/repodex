package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

func TestRunSearchHeaderLine(t *testing.T) {
	root := t.TempDir()
	copySearchFixture(t, root)
	writeSearchIndex(t, root)

	t.Run("scan backend", func(t *testing.T) {
		out, err := captureStdout(t, func() error {
			return runSearch(root, "alpha", 10, 0, false, "", false, false, false, false, false, "never", "", false, false, "md", true)
		})
		if err != nil {
			t.Fatalf("run search: %v", err)
		}
		header := firstLine(out)
		if !strings.HasPrefix(header, ">hits=") {
			t.Fatalf("expected header line, got %q", header)
		}
		if !strings.Contains(header, "ext=md") {
			t.Fatalf("expected ext=md in header, got %q", header)
		}
		if strings.Contains(header, "backend=") {
			t.Fatalf("expected no backend in header, got %q", header)
		}
		if strings.Contains(header, "|") {
			t.Fatalf("expected no flags in header, got %q", header)
		}
	})

	t.Run("mixed backend", func(t *testing.T) {
		out, err := captureStdout(t, func() error {
			return runSearch(root, "alpha", 10, 0, false, "", false, false, false, false, false, "never", "", false, false, "+md", true)
		})
		if err != nil {
			t.Fatalf("run search: %v", err)
		}
		header := firstLine(out)
		if !strings.HasPrefix(header, ">hits=") {
			t.Fatalf("expected header line, got %q", header)
		}
		if !strings.Contains(header, "ext=+md") {
			t.Fatalf("expected ext=+md in header, got %q", header)
		}
		if strings.Contains(header, "backend=") {
			t.Fatalf("expected no backend in header, got %q", header)
		}
	})

	t.Run("flags", func(t *testing.T) {
		out, err := captureStdout(t, func() error {
			return runSearch(root, "alpha", 10, 0, false, "", false, false, false, false, false, "never", "dec", true, true, "", false)
		})
		if err != nil {
			t.Fatalf("run search: %v", err)
		}
		header := firstLine(out)
		if !strings.Contains(header, "| dec w cc") {
			t.Fatalf("expected flags in header, got %q", header)
		}
		if strings.Contains(header, "ext=") {
			t.Fatalf("expected no ext in header, got %q", header)
		}
	})
}

func copySearchFixture(t *testing.T, root string) {
	t.Helper()
	copySearchFixtureFile(t, root, "main.go")
	copySearchFixtureFile(t, root, "README.md")
}

func copySearchFixtureFile(t *testing.T, root string, name string) {
	t.Helper()
	src := filepath.Join("..", "search", "testdata", "mixedrepo", name)
	dst := filepath.Join(root, name)
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatalf("write fixture %s: %v", name, err)
	}
}

func writeSearchIndex(t *testing.T, root string) {
	t.Helper()
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"go"}}); err != nil {
		t.Fatalf("config save failed: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "main.go"},
	}
	chunks := []index.ChunkEntry{
		{ChunkID: 1, FileID: 1, Path: "main.go", StartLine: 1, EndLine: 1, Snippet: "alpha"},
	}
	postings := map[string][]uint32{
		"alpha": {1},
	}
	if err := index.Serialize(root, files, chunks, postings); err != nil {
		t.Fatalf("serialize failed: %v", err)
	}
}

func firstLine(out string) string {
	lines := strings.Split(out, "\n")
	if len(lines) == 0 {
		return ""
	}
	return strings.TrimSpace(lines[0])
}
