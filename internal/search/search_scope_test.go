package search

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
)

func TestSearchScopeEnrichmentToggle(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "sample.go")
	writeFile(t, path, []byte(strings.Join([]string{
		"package main",
		"",
		"func first() {",
		"    call()",
		"}",
		"",
		"func second() {",
		"    first()",
		"}",
	}, "\n")))

	chunks := []index.ChunkEntry{
		{
			ChunkID:   1,
			FileID:    1,
			Path:      "sample.go",
			StartLine: 3,
			EndLine:   5,
			Snippet:   "func first() {\n    call()\n}",
		},
	}
	terms := map[string]index.TermInfo{
		"first": {Offset: 0, DF: 1},
	}
	postings := []uint32{1}
	cfg := config.DefaultRuntimeConfig()

	results, err := SearchWithIndex(root, cfg, chunks, nil, terms, postings, "first", Options{
		TopK:       1,
		MaxPerFile: 1,
		Scope:      true,
	})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].ScopeStartLine == 0 || results[0].ScopeEndLine == 0 {
		t.Fatalf("expected scope enrichment, got %d-%d", results[0].ScopeStartLine, results[0].ScopeEndLine)
	}

	noScope, err := SearchWithIndex(root, cfg, chunks, nil, terms, postings, "first", Options{
		TopK:       1,
		MaxPerFile: 1,
		Scope:      false,
	})
	if err != nil {
		t.Fatalf("search failed: %v", err)
	}
	if len(noScope) != 1 {
		t.Fatalf("expected 1 result, got %d", len(noScope))
	}
	if noScope[0].ScopeStartLine != 0 || noScope[0].ScopeEndLine != 0 {
		t.Fatalf("expected no scope enrichment, got %d-%d", noScope[0].ScopeStartLine, noScope[0].ScopeEndLine)
	}
}
