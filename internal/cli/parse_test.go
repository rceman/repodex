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
	if _, err := Parse([]string{"q", "git", "src", "extra"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseQWithWordsOnly(t *testing.T) {
	cmd, err := Parse([]string{"q", "Parse", "--exact"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "Parse" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if !cmd.WordsOnly {
		t.Fatalf("expected words-only modifier")
	}
	if cmd.GrepOnly || cmd.MatchCase {
		t.Fatalf("unexpected modifiers")
	}
}

func TestParseGrepCommand(t *testing.T) {
	cmd, err := Parse([]string{"grep", "Parse"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if !cmd.GrepOnly {
		t.Fatalf("expected grep-only modifier")
	}
}

func TestParseQWithMatchCase(t *testing.T) {
	cmd, err := Parse([]string{"q", "Parse", "--exact", "--case"})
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

func TestParseQRejectsDuplicatePath(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "src", "internal"}); err == nil {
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
	cmd, err := Parse([]string{"q", "git", "page:2"})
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

func TestParseQWithPageAlias(t *testing.T) {
	cmd, err := Parse([]string{"q", "git", "p:3"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Page != 3 {
		t.Fatalf("expected page 3, got %d", cmd.Page)
	}
}

func TestParseQWithPath(t *testing.T) {
	cmd, err := Parse([]string{"q", "Parse", "internal/cli"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.QPath != "internal/cli" {
		t.Fatalf("unexpected path %q", cmd.QPath)
	}
}

func TestParseQRejectsInPath(t *testing.T) {
	if _, err := Parse([]string{"q", "Parse", "in:internal/cli"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseSearchCommand(t *testing.T) {
	cmd, err := Parse([]string{"search", "Parse", "internal/cli", "--case"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "search" {
		t.Fatalf("expected action search, got %q", cmd.Action)
	}
	if cmd.QPath != "internal/cli" || !cmd.MatchCase {
		t.Fatalf("unexpected search parse result")
	}
}

func TestParseQRejectsInvalidPage(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "page:0"}); err == nil {
		t.Fatalf("expected invalid page error")
	}
}

func TestParseQRejectsDuplicatePage(t *testing.T) {
	if _, err := Parse([]string{"q", "git", "page:2", "page:3"}); err == nil {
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
	cmd, err := Parse([]string{"q", "ext:md", "usage"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "ext:md" {
		t.Fatalf("unexpected query %q", cmd.Q)
	}
	if cmd.QPath != "usage" {
		t.Fatalf("unexpected path %q", cmd.QPath)
	}
	if cmd.ExtFilterProvided {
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

func TestParseQMissingQuery(t *testing.T) {
	if _, err := Parse([]string{"q"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseQWithQueryNamedFilter(t *testing.T) {
	cmd, err := Parse([]string{"q", "grep"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Q != "grep" {
		t.Fatalf("unexpected query %q", cmd.Q)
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
	if cmd.FilesLines {
		t.Fatalf("unexpected files lines flag true")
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

func TestParseFilesLinesFlag(t *testing.T) {
	cmd, err := Parse([]string{"files", "--lines"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if !cmd.FilesLines {
		t.Fatalf("expected FilesLines=true")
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

func TestParseMapSnapshotSyncFull(t *testing.T) {
	cmd, err := Parse([]string{"map", "snapshot", "sync", "--full"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if !cmd.MapDiffFull {
		t.Fatalf("expected MapDiffFull=true")
	}
	if cmd.MapMode != "snapshot_sync" {
		t.Fatalf("unexpected map mode %q", cmd.MapMode)
	}
}

func TestParseMapFullWithoutSync(t *testing.T) {
	if _, err := Parse([]string{"map", "--full"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseMapInvalidFormat(t *testing.T) {
	if _, err := Parse([]string{"map", "format:wat"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseUpdateCommand(t *testing.T) {
	cmd, err := Parse([]string{"update"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "update" {
		t.Fatalf("unexpected action %q", cmd.Action)
	}
}

func TestParseMemInit(t *testing.T) {
	cmd, err := Parse([]string{"mem", "init"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "mem" || cmd.Subcommand != "init" {
		t.Fatalf("unexpected command: action=%q subcommand=%q", cmd.Action, cmd.Subcommand)
	}
	if cmd.MemName != "" {
		t.Fatalf("expected empty name, got %q", cmd.MemName)
	}
}

func TestParseMemInitWithName(t *testing.T) {
	cmd, err := Parse([]string{"mem", "init", "--name", "prism"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.MemName != "prism" {
		t.Fatalf("unexpected name %q", cmd.MemName)
	}
}

func TestParseMemWhoami(t *testing.T) {
	cmd, err := Parse([]string{"mem", "whoami"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "mem" || cmd.Subcommand != "whoami" {
		t.Fatalf("unexpected command: action=%q subcommand=%q", cmd.Action, cmd.Subcommand)
	}
}

func TestParseMemPath(t *testing.T) {
	cmd, err := Parse([]string{"mem", "path"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "mem" || cmd.Subcommand != "path" {
		t.Fatalf("unexpected command: action=%q subcommand=%q", cmd.Action, cmd.Subcommand)
	}
}

func TestParseMemLogsDefaults(t *testing.T) {
	cmd, err := Parse([]string{"mem", "logs"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "mem" || cmd.Subcommand != "logs" {
		t.Fatalf("unexpected command: action=%q subcommand=%q", cmd.Action, cmd.Subcommand)
	}
	if cmd.MemLogsLimit != 50 {
		t.Fatalf("limit=%d, want 50", cmd.MemLogsLimit)
	}
	if cmd.MemLogsSince != "" || cmd.MemLogsContains != "" {
		t.Fatalf("unexpected logs filters: since=%q contains=%q", cmd.MemLogsSince, cmd.MemLogsContains)
	}
}

func TestParseMemLogsFlags(t *testing.T) {
	cmd, err := Parse([]string{"mem", "logs", "--limit", "7", "--since", "2026-02-06T18:42:13.127Z", "--contains", "mem init"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.MemLogsLimit != 7 {
		t.Fatalf("limit=%d, want 7", cmd.MemLogsLimit)
	}
	if cmd.MemLogsSince != "2026-02-06T18:42:13.127Z" {
		t.Fatalf("since=%q", cmd.MemLogsSince)
	}
	if cmd.MemLogsContains != "mem init" {
		t.Fatalf("contains=%q", cmd.MemLogsContains)
	}
}

func TestParseMemUsage(t *testing.T) {
	if _, err := Parse([]string{"mem"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"mem", "init", "--name"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"mem", "whoami", "--json"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"mem", "path", "extra"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"mem", "logs", "--limit", "0"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"mem", "logs", "--since"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"mem", "logs", "--unknown"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := Parse([]string{"mem", "whomai"}); err == nil {
		t.Fatalf("expected error")
	}
}
