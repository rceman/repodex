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

func TestParseQRejectsExtraToken(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "failed"}); err == nil {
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

func TestParseQWithSections(t *testing.T) {
	cmd, err := Parse([]string{"q", "Parse", "sections"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if !cmd.QSections {
		t.Fatalf("expected sections flag")
	}
}

func TestParseQRejectsExtraTokenWithFilter(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "failed", "use"}); err == nil {
		t.Fatalf("expected error")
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

func TestParseQAllowsDashDashToken(t *testing.T) {
	cmd, err := Parse([]string{"q", "--limit"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "--limit" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
}

func TestParseQWithPage(t *testing.T) {
	cmd, err := Parse([]string{"q", "git", "p:2"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "git" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.Page != 2 {
		t.Fatalf("expected page 2, got %d", cmd.Page)
	}
}

func TestParseQWithInPath(t *testing.T) {
	cmd, err := Parse([]string{"q", "Parse", "in:internal/cli"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.QPath != "internal/cli" {
		t.Fatalf("unexpected in path %q", cmd.QPath)
	}
}

func TestParseQRejectsDuplicateInPath(t *testing.T) {
	if _, err := Parse([]string{"q", "Parse", "in:internal/app", "in:internal/cli"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseQRejectsEmptyInPath(t *testing.T) {
	if _, err := Parse([]string{"q", "Parse", "in:"}); err == nil {
		t.Fatalf("expected error")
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
	if _, err := Parse([]string{"q", "ext:md", "usage"}); err == nil {
		t.Fatalf("expected error")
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

func TestParseQWithQueryNamedFilter(t *testing.T) {
	cmd, err := Parse([]string{"q", "dec"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "dec" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.FilterKind != "" {
		t.Fatalf("unexpected filter %q", cmd.FilterKind)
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

func TestParseSymbol(t *testing.T) {
	cmd, err := Parse([]string{"symbol", "cmd/tokenizer/main.go", "54"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "symbol" {
		t.Fatalf("expected action symbol, got %q", cmd.Action)
	}
	if cmd.SymbolPath != "cmd/tokenizer/main.go" {
		t.Fatalf("unexpected path %q", cmd.SymbolPath)
	}
	if cmd.SymbolLine != 54 {
		t.Fatalf("unexpected line %d", cmd.SymbolLine)
	}
}

func TestParseSymbolUsage(t *testing.T) {
	if _, err := Parse([]string{"symbol"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"symbol", "a.go"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"symbol", "a.go", "0"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"symbol", "a.go", "nope"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"symbol", "a.go", "1", "extra"}); err == nil {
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
	if !cmd.FilesTree || cmd.FilesFull {
		t.Fatalf("unexpected files flags tree=%v full=%v", cmd.FilesTree, cmd.FilesFull)
	}
}

func TestParseFilesFullFlag(t *testing.T) {
	cmd, err := Parse([]string{"files", "--full"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "files" {
		t.Fatalf("expected action files, got %q", cmd.Action)
	}
	if cmd.FilesTree || !cmd.FilesFull {
		t.Fatalf("unexpected files flags tree=%v full=%v", cmd.FilesTree, cmd.FilesFull)
	}
}

func TestParseFilesTreeFlag(t *testing.T) {
	cmd, err := Parse([]string{"files", "--tree"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "files" {
		t.Fatalf("expected action files, got %q", cmd.Action)
	}
	if !cmd.FilesTree || cmd.FilesFull {
		t.Fatalf("unexpected files flags tree=%v full=%v", cmd.FilesTree, cmd.FilesFull)
	}
}

func TestParseFilesTreeFullConflict(t *testing.T) {
	if _, err := Parse([]string{"files", "--tree", "--full"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseTokensDefaults(t *testing.T) {
	cmd, err := Parse([]string{"tokens"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "tokens" {
		t.Fatalf("expected action tokens, got %q", cmd.Action)
	}
	if cmd.Path != "" {
		t.Fatalf("unexpected path %q", cmd.Path)
	}
	if cmd.Timing {
		t.Fatalf("unexpected timing flag")
	}
}

func TestParseTokensPath(t *testing.T) {
	cmd, err := Parse([]string{"tokens", "internal"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "tokens" {
		t.Fatalf("expected action tokens, got %q", cmd.Action)
	}
	if cmd.Path != "internal" {
		t.Fatalf("unexpected path %q", cmd.Path)
	}
	if cmd.Timing {
		t.Fatalf("unexpected timing flag")
	}
}

func TestParseTokensTimeOnly(t *testing.T) {
	cmd, err := Parse([]string{"tokens", "--time"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "tokens" {
		t.Fatalf("expected action tokens, got %q", cmd.Action)
	}
	if cmd.Path != "" {
		t.Fatalf("unexpected path %q", cmd.Path)
	}
	if !cmd.Timing {
		t.Fatalf("expected timing flag")
	}
}

func TestParseTokensPathAndTime(t *testing.T) {
	cmd, err := Parse([]string{"tokens", "internal", "--time"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Path != "internal" {
		t.Fatalf("unexpected path %q", cmd.Path)
	}
	if !cmd.Timing {
		t.Fatalf("expected timing flag")
	}
}

func TestParseTokensUsage(t *testing.T) {
	if _, err := Parse([]string{"tokens", "a", "extra"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseRules(t *testing.T) {
	cmd, err := Parse([]string{"rules"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "rules" {
		t.Fatalf("expected action rules, got %q", cmd.Action)
	}
}

func TestParseRulesUsage(t *testing.T) {
	if _, err := Parse([]string{"rules", "extra"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseFilesWithFlagsAndGlob(t *testing.T) {
	cmd, err := Parse([]string{"files", "ext:go,md", "internal/**/*.go"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.FilesGlob != "internal/**/*.go" {
		t.Fatalf("unexpected glob %q", cmd.FilesGlob)
	}
	if !cmd.FilesExtProvided || cmd.FilesExt != "go,md" {
		t.Fatalf("unexpected ext %q", cmd.FilesExt)
	}
}

func TestParseFilesFlagsBeforeGlob(t *testing.T) {
	cmd, err := Parse([]string{"files", "ext:.go", "cmd/**"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.FilesGlob != "cmd/**" {
		t.Fatalf("unexpected glob %q", cmd.FilesGlob)
	}
	if !cmd.FilesExtProvided || cmd.FilesExt != ".go" {
		t.Fatalf("unexpected ext %q", cmd.FilesExt)
	}
}

func TestParseFilesInvalidLimit(t *testing.T) {
	if _, err := Parse([]string{"files", "--limit", "2"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseMapFormatCompact(t *testing.T) {
	cmd, err := Parse([]string{"map", "format:compact"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "map" {
		t.Fatalf("expected action map, got %q", cmd.Action)
	}
	if cmd.StructureFormat != "compact" {
		t.Fatalf("unexpected format %q", cmd.StructureFormat)
	}
	if cmd.MapMode != "" {
		t.Fatalf("unexpected map mode %q", cmd.MapMode)
	}
}

func TestParseMapSnapshotFormatCompact(t *testing.T) {
	cmd, err := Parse([]string{"map", "snapshot", "format:compact"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.MapMode != "snapshot" {
		t.Fatalf("unexpected map mode %q", cmd.MapMode)
	}
	if cmd.StructureFormat != "compact" {
		t.Fatalf("unexpected format %q", cmd.StructureFormat)
	}
}

func TestParseMapSnapshotSyncFormatOriginal(t *testing.T) {
	cmd, err := Parse([]string{"map", "snapshot", "sync", "format:original"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.MapMode != "snapshot_sync" {
		t.Fatalf("unexpected map mode %q", cmd.MapMode)
	}
	if cmd.StructureFormat != "original" {
		t.Fatalf("unexpected format %q", cmd.StructureFormat)
	}
}

func TestParseMapInvalidFormat(t *testing.T) {
	if _, err := Parse([]string{"map", "format:wat"}); err == nil {
		t.Fatalf("expected error")
	}
}
