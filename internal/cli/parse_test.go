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
}

func TestParseQRejectsTrailingNumber(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "failed", "15"}); err == nil {
		t.Fatalf("expected trailing number error")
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

func TestParseQRejectsTrailingNumberWithFilter(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "failed", "15", "use"}); err == nil {
		t.Fatalf("expected trailing number error")
	}
}

func TestParseQNumericQuery(t *testing.T) {
	cmd, err := Parse([]string{"q", "404"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "404" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
}

func TestParseQRejectsFlags(t *testing.T) {
	if _, err := Parse([]string{"q", "--json", "foo"}); err == nil {
		t.Fatalf("expected flag error")
	}
}

func TestParseQWithPage(t *testing.T) {
	cmd, err := Parse([]string{"q", "git", "failed", "p:2"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "git failed" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.Page != 2 {
		t.Fatalf("expected page 2, got %d", cmd.Page)
	}
}

func TestParseQRejectsInvalidPage(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "p:0"}); err == nil {
		t.Fatalf("expected invalid page error")
	}
}

func TestParseQRejectsDuplicatePage(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "p:2", "p:3"}); err == nil {
		t.Fatalf("expected duplicate page error")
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
	if _, err := Parse([]string{"q", "ext:md", "usage", "20"}); err == nil {
		t.Fatalf("expected trailing number error")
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

func TestParseHash(t *testing.T) {
	cmd, err := Parse([]string{"hash", "internal/app/app.go"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "hash" {
		t.Fatalf("expected action hash, got %q", cmd.Action)
	}
	if cmd.Path != "internal/app/app.go" {
		t.Fatalf("unexpected path %q", cmd.Path)
	}
}

func TestParseHashUsage(t *testing.T) {
	if _, err := Parse([]string{"hash"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"hash", "a.go", "extra"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseEtag(t *testing.T) {
	cmd, err := Parse([]string{"etag", "internal/app/app.go", "10-12"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "etag" {
		t.Fatalf("expected action etag, got %q", cmd.Action)
	}
	if cmd.Path != "internal/app/app.go" {
		t.Fatalf("unexpected path %q", cmd.Path)
	}
	if cmd.Range != "10-12" {
		t.Fatalf("unexpected range %q", cmd.Range)
	}
}

func TestParseEtagUsage(t *testing.T) {
	if _, err := Parse([]string{"etag"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"etag", "a.go"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"etag", "a.go", "1", "extra"}); err == nil {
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
