package search

import (
	"testing"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

func TestParseExtFilterOnlyMode(t *testing.T) {
	spec, err := ParseExtFilter("md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	assertExtSet(t, spec.Only, "md")
}

func TestParseExtFilterOnlyModeMulti(t *testing.T) {
	spec, err := ParseExtFilter("md,txt")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	assertExtSet(t, spec.Only, "md", "txt")
}

func TestParseExtFilterAddMode(t *testing.T) {
	spec, err := ParseExtFilter("+md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	assertExtSet(t, spec.Adds, "md")
}

func TestParseExtFilterDeleteMode(t *testing.T) {
	spec, err := ParseExtFilter("-md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	assertExtSet(t, spec.Dels, "md")
}

func TestParseExtFilterCombined(t *testing.T) {
	spec, err := ParseExtFilter("+md,-txt")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	assertExtSet(t, spec.Adds, "md")
	assertExtSet(t, spec.Dels, "txt")
}

func TestParseExtFilterNormalization(t *testing.T) {
	spec, err := ParseExtFilter(".MD")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	assertExtSet(t, spec.Only, "md")
}

func TestParseExtFilterMixedModeError(t *testing.T) {
	if _, err := ParseExtFilter("md,+txt"); err == nil {
		t.Fatalf("expected mixed mode error")
	}
}

func TestSearchExtFilterIntegration(t *testing.T) {
	root := t.TempDir()
	buildExtFilterIndex(t, root)

	results, err := Search(root, "alpha", Options{})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	paths := collectPaths(results)
	if len(paths) != 2 || paths["main.go"] == 0 || paths["README.md"] == 0 {
		t.Fatalf("expected both paths, got %v", paths)
	}

	onlySpec, err := ParseExtFilter("md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	results, err = Search(root, "alpha", Options{ExtFilter: &onlySpec})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(results) != 1 || results[0].Path != "README.md" {
		t.Fatalf("expected only README.md result, got %v", results)
	}

	addSpec, err := ParseExtFilter("+md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	results, err = Search(root, "alpha", Options{ExtFilter: &addSpec})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	paths = collectPaths(results)
	if len(paths) != 2 || paths["main.go"] == 0 || paths["README.md"] == 0 {
		t.Fatalf("expected both paths, got %v", paths)
	}

	delSpec, err := ParseExtFilter("-go")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	results, err = Search(root, "alpha", Options{ExtFilter: &delSpec})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected no results, got %v", results)
	}

	combinedSpec, err := ParseExtFilter("+md,-go")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	results, err = Search(root, "alpha", Options{ExtFilter: &combinedSpec})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(results) != 1 || results[0].Path != "README.md" {
		t.Fatalf("expected only README.md result, got %v", results)
	}
}

func assertExtSet(t *testing.T, got map[string]struct{}, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("expected %d entries, got %d", len(want), len(got))
	}
	for _, ext := range want {
		if _, ok := got[ext]; !ok {
			t.Fatalf("missing extension %q", ext)
		}
	}
}

func collectPaths(results []Result) map[string]int {
	paths := make(map[string]int)
	for _, res := range results {
		paths[res.Path]++
	}
	return paths
}

func buildExtFilterIndex(t *testing.T, root string) {
	t.Helper()
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"go"}}); err != nil {
		t.Fatalf("config save failed: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "main.go"},
		{FileID: 2, Path: "README.md"},
	}
	chunks := []index.ChunkEntry{
		{ChunkID: 1, FileID: 1, Path: "main.go", StartLine: 1, EndLine: 1, Snippet: "alpha"},
		{ChunkID: 2, FileID: 2, Path: "README.md", StartLine: 1, EndLine: 1, Snippet: "alpha"},
	}
	postings := map[string][]uint32{
		"alpha": {1, 2},
	}
	if err := index.Serialize(root, files, chunks, postings); err != nil {
		t.Fatalf("serialize failed: %v", err)
	}
}
