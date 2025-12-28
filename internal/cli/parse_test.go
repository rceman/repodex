package cli

import "testing"

func TestParseQSingleWord(t *testing.T) {
	cmd, err := Parse([]string{"q", "RunSearch"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "search" {
		t.Fatalf("expected action search, got %q", cmd.Action)
	}
	if cmd.Q != "RunSearch" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.TopK != 0 {
		t.Fatalf("expected default top_k, got %d", cmd.TopK)
	}
}

func TestParseQMultiWordDefaultTopK(t *testing.T) {
	cmd, err := Parse([]string{"q", "git", "failed"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "search" {
		t.Fatalf("expected action search, got %q", cmd.Action)
	}
	if cmd.Q != "git failed" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.TopK != 0 {
		t.Fatalf("expected default top_k, got %d", cmd.TopK)
	}
}

func TestParseQMultiWordWithTopK(t *testing.T) {
	cmd, err := Parse([]string{"q", "git", "failed", "15"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "search" {
		t.Fatalf("expected action search, got %q", cmd.Action)
	}
	if cmd.Q != "git failed" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.TopK != 15 {
		t.Fatalf("expected top_k 15, got %d", cmd.TopK)
	}
}

func TestParseQWithFilters(t *testing.T) {
	cmd, err := Parse([]string{"q", "Parse", "dec"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "Parse" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.FilterKind != "dec" {
		t.Fatalf("expected filter dec, got %q", cmd.FilterKind)
	}
	if cmd.WordsOnly || cmd.MatchCase {
		t.Fatalf("unexpected modifiers")
	}
}

func TestParseQWithUseAndWords(t *testing.T) {
	cmd, err := Parse([]string{"q", "Parse", "use", "w"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "Parse" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.FilterKind != "use" {
		t.Fatalf("expected filter use, got %q", cmd.FilterKind)
	}
	if !cmd.WordsOnly {
		t.Fatalf("expected words-only modifier")
	}
}

func TestParseQWithMatchCase(t *testing.T) {
	cmd, err := Parse([]string{"q", "Parse", "use", "w", "cc"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if !cmd.MatchCase {
		t.Fatalf("expected match-case modifier")
	}
}

func TestParseQTopKBeforeFilter(t *testing.T) {
	cmd, err := Parse([]string{"q", "git", "failed", "15", "use"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "git failed" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.TopK != 15 {
		t.Fatalf("expected top_k 15, got %d", cmd.TopK)
	}
	if cmd.FilterKind != "use" {
		t.Fatalf("expected filter use, got %q", cmd.FilterKind)
	}
}

func TestParseQWithExtFilterTail(t *testing.T) {
	cmd, err := Parse([]string{"q", "usage", "ext:md"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "usage" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if !cmd.ExtFilterProvided || cmd.ExtFilter != "md" {
		t.Fatalf("unexpected ext filter: %q", cmd.ExtFilter)
	}
}

func TestParseQWithExtFilterMiddle(t *testing.T) {
	cmd, err := Parse([]string{"q", "ext:md", "usage", "20"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "usage" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.TopK != 20 {
		t.Fatalf("expected top_k 20, got %d", cmd.TopK)
	}
	if !cmd.ExtFilterProvided || cmd.ExtFilter != "md" {
		t.Fatalf("unexpected ext filter: %q", cmd.ExtFilter)
	}
}

func TestParseQWithExtFilterLastWins(t *testing.T) {
	cmd, err := Parse([]string{"q", "usage", "ext:md", "ext:txt"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "usage" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if !cmd.ExtFilterProvided || cmd.ExtFilter != "txt" {
		t.Fatalf("unexpected ext filter: %q", cmd.ExtFilter)
	}
}

func TestParseQConflictingFilters(t *testing.T) {
	if _, err := Parse([]string{"q", "Parse", "dec", "use"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseQMissingQuery(t *testing.T) {
	if _, err := Parse([]string{"q"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseQMissingQueryWithFilter(t *testing.T) {
	if _, err := Parse([]string{"q", "dec"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseList(t *testing.T) {
	cmd, err := Parse([]string{"list", "internal/app/app.go"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "list" {
		t.Fatalf("expected action list, got %q", cmd.Action)
	}
	if cmd.Path != "internal/app/app.go" {
		t.Fatalf("unexpected path %q", cmd.Path)
	}
}

func TestParseListUsage(t *testing.T) {
	if _, err := Parse([]string{"list"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"list", "a.go", "extra"}); err == nil {
		t.Fatalf("expected error")
	}
}
