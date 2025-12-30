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
	if cmd.Page != 1 {
		t.Fatalf("expected page 1, got %d", cmd.Page)
	}
	if !cmd.QMode {
		t.Fatalf("expected q mode")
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
	if cmd.Page != 1 {
		t.Fatalf("expected page 1, got %d", cmd.Page)
	}
	if !cmd.QMode {
		t.Fatalf("expected q mode")
	}
}

func TestParseQRejectsTopK(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "failed", "15"}); err == nil {
		t.Fatalf("expected error")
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

func TestParseQWithIdxOnly(t *testing.T) {
	cmd, err := Parse([]string{"q", "lines=", "idx"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "lines=" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.QBackend != "idx" {
		t.Fatalf("expected idx backend, got %q", cmd.QBackend)
	}
}

func TestParseQWithGrepOnly(t *testing.T) {
	cmd, err := Parse([]string{"q", "lines=", "grep"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "lines=" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.QBackend != "grep" {
		t.Fatalf("expected grep backend, got %q", cmd.QBackend)
	}
}

func TestParseQWithIdxAndGrep(t *testing.T) {
	if _, err := Parse([]string{"q", "lines=", "idx", "grep"}); err == nil {
		t.Fatalf("expected error")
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
	if _, err := Parse([]string{"q", "git", "failed", "15", "use"}); err == nil {
		t.Fatalf("expected error")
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
	cmd, err := Parse([]string{"q", "ext:md", "usage", "p:2"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "usage" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.Page != 2 {
		t.Fatalf("expected page 2, got %d", cmd.Page)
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

func TestParseQWithPage(t *testing.T) {
	cmd, err := Parse([]string{"q", "Parse", "p:2"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Page != 2 {
		t.Fatalf("expected page 2, got %d", cmd.Page)
	}
	if cmd.Q != "Parse" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
}

func TestParseQInvalidPage(t *testing.T) {
	if _, err := Parse([]string{"q", "Parse", "p:0"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"q", "Parse", "p:bad"}); err == nil {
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

func TestParseFilesDefaults(t *testing.T) {
	cmd, err := Parse([]string{"files"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "files" {
		t.Fatalf("expected action files, got %q", cmd.Action)
	}
	if cmd.FilesGlob != "" {
		t.Fatalf("unexpected glob %q", cmd.FilesGlob)
	}
	if cmd.FilesExtProvided || cmd.FilesExt != "" {
		t.Fatalf("unexpected ext %q", cmd.FilesExt)
	}
	if cmd.FilesLimit != 0 {
		t.Fatalf("unexpected limit %d", cmd.FilesLimit)
	}
}

func TestParseFilesWithFlagsAndGlob(t *testing.T) {
	cmd, err := Parse([]string{"files", "--ext", "go,md", "internal/**/*.go", "--limit", "12"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.FilesGlob != "internal/**/*.go" {
		t.Fatalf("unexpected glob %q", cmd.FilesGlob)
	}
	if !cmd.FilesExtProvided || cmd.FilesExt != "go,md" {
		t.Fatalf("unexpected ext %q", cmd.FilesExt)
	}
	if cmd.FilesLimit != 12 {
		t.Fatalf("unexpected limit %d", cmd.FilesLimit)
	}
}

func TestParseFilesFlagsBeforeGlob(t *testing.T) {
	cmd, err := Parse([]string{"files", "--limit", "2", "--ext", ".go", "cmd/**"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.FilesGlob != "cmd/**" {
		t.Fatalf("unexpected glob %q", cmd.FilesGlob)
	}
	if !cmd.FilesExtProvided || cmd.FilesExt != ".go" {
		t.Fatalf("unexpected ext %q", cmd.FilesExt)
	}
	if cmd.FilesLimit != 2 {
		t.Fatalf("unexpected limit %d", cmd.FilesLimit)
	}
}

func TestParseFilesInvalidLimit(t *testing.T) {
	if _, err := Parse([]string{"files", "--limit", "0"}); err == nil {
		t.Fatalf("expected error")
	}
}
