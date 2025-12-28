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

func TestParseQMissingQuery(t *testing.T) {
	if _, err := Parse([]string{"q"}); err == nil {
		t.Fatalf("expected error")
	}
}
