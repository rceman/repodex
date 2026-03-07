package cli

import (
	"strings"
	"testing"
)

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

func TestParseQWithMultiplePaths(t *testing.T) {
	cmd, err := Parse([]string{"q", "git", "src", "extra"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(cmd.QPaths) != 2 || cmd.QPaths[0] != "src" || cmd.QPaths[1] != "extra" {
		t.Fatalf("unexpected paths %#v", cmd.QPaths)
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

func TestParseQAllowsManyPaths(t *testing.T) {
	cmd, err := Parse([]string{"q", "git", "src", "internal"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if len(cmd.QPaths) != 2 || cmd.QPaths[0] != "src" || cmd.QPaths[1] != "internal" {
		t.Fatalf("unexpected paths %#v", cmd.QPaths)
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
	if len(cmd.QPaths) != 1 || cmd.QPaths[0] != "internal/cli" {
		t.Fatalf("unexpected paths %#v", cmd.QPaths)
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
	if len(cmd.QPaths) != 1 || cmd.QPaths[0] != "internal/cli" || !cmd.MatchCase {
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
	if len(cmd.QPaths) != 1 || cmd.QPaths[0] != "usage" {
		t.Fatalf("unexpected paths %#v", cmd.QPaths)
	}
	if cmd.ExtFilterProvided {
		t.Fatalf("unexpected ext filter: %q", cmd.ExtFilter)
	}
}

func TestParseSearchWithSelectedFiles(t *testing.T) {
	cmd, err := Parse([]string{
		"search",
		"ANYDESK_VM_UNIX_SOCKET_HOST|workspace/vm_agent.sock|volumes|workspace",
		"docker-compose.split.yml",
		".env.example",
		"scripts/start_control_plane.sh",
		"scripts/start_vm_bridge_agent.sh",
	})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	want := []string{
		"docker-compose.split.yml",
		".env.example",
		"scripts/start_control_plane.sh",
		"scripts/start_vm_bridge_agent.sh",
	}
	if len(cmd.QPaths) != len(want) {
		t.Fatalf("unexpected paths %#v", cmd.QPaths)
	}
	for i := range want {
		if cmd.QPaths[i] != want[i] {
			t.Fatalf("unexpected path at %d: %q", i, cmd.QPaths[i])
		}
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
	} else if !strings.Contains(err.Error(), "reposuite dex (compat: repodex) list <path>") {
		t.Fatalf("unexpected usage %q", err.Error())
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
	} else if !strings.Contains(err.Error(), "reposuite dex (compat: repodex) symbol <path> <line>") {
		t.Fatalf("unexpected usage %q", err.Error())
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
	} else if !strings.Contains(err.Error(), "reposuite dex (compat: repodex) tokens [path] [--time]") {
		t.Fatalf("unexpected usage %q", err.Error())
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

func TestParseStatusCommand(t *testing.T) {
	cmd, err := Parse([]string{"status"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "status" {
		t.Fatalf("unexpected action %q", cmd.Action)
	}
}

func TestParseStatusUnknownFlag(t *testing.T) {
	if _, err := Parse([]string{"status", "--json"}); err == nil {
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

func TestParseUpdateUnknownFlag(t *testing.T) {
	if _, err := Parse([]string{"update", "--install"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParseIndexStatusJSON(t *testing.T) {
	cmd, err := Parse([]string{"index", "status", "--json"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "index" {
		t.Fatalf("unexpected action %q", cmd.Action)
	}
	if cmd.Subcommand != "status" {
		t.Fatalf("unexpected subcommand %q", cmd.Subcommand)
	}
	if !cmd.JSON {
		t.Fatalf("expected json=true")
	}
}

func TestParsePopularityCommand(t *testing.T) {
	cmd, err := Parse([]string{"popularity"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "popularity" {
		t.Fatalf("unexpected action %q", cmd.Action)
	}
	if cmd.Subcommand != "" {
		t.Fatalf("unexpected subcommand %q", cmd.Subcommand)
	}
	if cmd.Page != 1 {
		t.Fatalf("unexpected page %d", cmd.Page)
	}
}

func TestParsePopularitySyncCommand(t *testing.T) {
	cmd, err := Parse([]string{"popularity", "sync"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "popularity" {
		t.Fatalf("unexpected action %q", cmd.Action)
	}
	if cmd.Subcommand != "sync" {
		t.Fatalf("unexpected subcommand %q", cmd.Subcommand)
	}
}

func TestParsePopAlias(t *testing.T) {
	cmd, err := Parse([]string{"pop", "sync"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "popularity" {
		t.Fatalf("unexpected action %q", cmd.Action)
	}
	if cmd.Subcommand != "sync" {
		t.Fatalf("unexpected subcommand %q", cmd.Subcommand)
	}
}

func TestParsePopularityUsage(t *testing.T) {
	if _, err := Parse([]string{"popularity", "status"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestParsePopularityPage(t *testing.T) {
	cmd, err := Parse([]string{"popularity", "page:2"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "popularity" || cmd.Subcommand != "" || cmd.Page != 2 {
		t.Fatalf("unexpected parse result: %#v", cmd)
	}
}

func TestParsePopularityPageAlias(t *testing.T) {
	cmd, err := Parse([]string{"pop", "p:3"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "popularity" || cmd.Page != 3 {
		t.Fatalf("unexpected parse result: %#v", cmd)
	}
}

func TestParseHotCommand(t *testing.T) {
	cmd, err := Parse([]string{"hot"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "hot" || cmd.Page != 1 || cmd.Subcommand != "" {
		t.Fatalf("unexpected parse result: %#v", cmd)
	}
}

func TestParseHotPageAndSort(t *testing.T) {
	cmd, err := Parse([]string{"hot", "--by=recent", "p:2"})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if cmd.Action != "hot" || cmd.Subcommand != "recent" || cmd.Page != 2 {
		t.Fatalf("unexpected parse result: %#v", cmd)
	}
}
