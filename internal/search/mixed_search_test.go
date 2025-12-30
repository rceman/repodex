package search

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

func TestSearchMixedBackends(t *testing.T) {
	root := t.TempDir()
	copyMixedFixture(t, root)
	writeMixedIndex(t, root)

	report, err := SearchMixed(root, "alpha", Options{TopK: 10})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if report.Backend != backendIndex {
		t.Fatalf("expected backend index, got %q", report.Backend)
	}
	paths := collectSearchPaths(report.Results)
	if paths["main.go"] == 0 {
		t.Fatalf("expected main.go hit, got %v", paths)
	}

	onlySpec, err := ParseExtFilter("md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	report, err = SearchMixed(root, "alpha", Options{TopK: 10, ExtFilter: &onlySpec})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if report.Backend != backendScan {
		t.Fatalf("expected backend scan, got %q", report.Backend)
	}
	paths = collectSearchPaths(report.Results)
	if paths["README.md"] == 0 || paths["main.go"] != 0 {
		t.Fatalf("expected only README.md hit, got %v", paths)
	}

	addSpec, err := ParseExtFilter("+md")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	report, err = SearchMixed(root, "alpha", Options{TopK: 10, ExtFilter: &addSpec})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if report.Backend != backendMixed {
		t.Fatalf("expected backend mixed, got %q", report.Backend)
	}
	paths = collectSearchPaths(report.Results)
	if paths["main.go"] == 0 || paths["README.md"] == 0 {
		t.Fatalf("expected both paths, got %v", paths)
	}
}

func TestSearchMixedExtEquivalence(t *testing.T) {
	root := t.TempDir()
	copyMixedFixture(t, root)
	writeMixedIndex(t, root)

	base, err := SearchMixed(root, "alpha", Options{TopK: 10})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}

	spec, err := ParseExtFilter("go")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	withExt, err := SearchMixed(root, "alpha", Options{TopK: 10, ExtFilter: &spec})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}

	if len(base.Results) != len(withExt.Results) {
		t.Fatalf("expected identical result counts, got %d vs %d", len(base.Results), len(withExt.Results))
	}
	for i := range base.Results {
		if base.Results[i].Path != withExt.Results[i].Path || base.Results[i].StartLine != withExt.Results[i].StartLine || base.Results[i].EndLine != withExt.Results[i].EndLine {
			t.Fatalf("expected identical results, got %v vs %v", base.Results[i], withExt.Results[i])
		}
	}
}

func copyMixedFixture(t *testing.T, root string) {
	t.Helper()
	copyFixtureFile(t, root, "main.go")
	copyFixtureFile(t, root, "README.md")
}

func copyFixtureFile(t *testing.T, root string, name string) {
	t.Helper()
	src := filepath.Join("testdata", "mixedrepo", name)
	dst := filepath.Join(root, name)
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		t.Fatalf("write fixture %s: %v", name, err)
	}
}

func writeMixedIndex(t *testing.T, root string) {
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

func collectSearchPaths(results []Result) map[string]int {
	paths := make(map[string]int)
	for _, res := range results {
		paths[res.Path]++
	}
	return paths
}

func TestScanQueryTermsDottedFallback(t *testing.T) {
	cfg := config.DefaultRuntimeConfig().Token
	cfg.MinTokenLen = 3

	terms := scanQueryTerms("cmd.Q", cfg, false)
	if len(terms) != 1 || terms[0] != "cmd.q" {
		t.Fatalf("expected cmd.q term, got %v", terms)
	}
}

func TestScanQueryTermsDottedParts(t *testing.T) {
	cfg := config.DefaultRuntimeConfig().Token
	cfg.MinTokenLen = 3

	terms := scanQueryTerms("http.Client", cfg, false)
	if len(terms) != 2 || !containsTerm(terms, "http") || !containsTerm(terms, "client") {
		t.Fatalf("expected http and client terms, got %v", terms)
	}
	if containsTerm(terms, "http.client") {
		t.Fatalf("unexpected composite term http.client for scan terms, got %v", terms)
	}
}

func TestScanQueryTermsDottedMatchCase(t *testing.T) {
	cfg := config.DefaultRuntimeConfig().Token
	cfg.MinTokenLen = 3

	terms := scanQueryTerms("cmd.Q", cfg, true)
	if len(terms) != 1 || terms[0] != "cmd.Q" {
		t.Fatalf("expected cmd.Q term, got %v", terms)
	}
}

func containsTerm(terms []string, want string) bool {
	for _, term := range terms {
		if term == want {
			return true
		}
	}
	return false
}
