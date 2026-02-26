package app

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/store"
)

func TestRenderQPageFixture(t *testing.T) {
	idxEntries := []qEntry{
		{Path: "internal/app/app.go", Line: 910, Text: `[R1] return fmt.Errorf("git failed")`},
		{Path: "internal/app/git.go", Line: 44, Text: `[R1] const gitFailMsg = "git failed"`},
		{Path: "internal/format/search.go", Line: 262, Text: `[R1] // "git failed" should be printed as a single entry`},
		{Path: "internal/search/search.go", Line: 312, Text: `[R1] // git failed: fallback to literal scan`},
		{Path: "cmd/repodex/main.go", Line: 77, Text: `[R1] case "git": // failed is handled elsewhere`},
		{Path: "internal/app/app.go", Line: 912, Text: `[R1] log.Printf("git operation failed: %v", err)`},
		{Path: "internal/app/app.go", Line: 940, Text: `[R1] if strings.Contains(msg, "failed") && strings.Contains(msg, "git") {}`},
		{Path: "internal/app/git.go", Line: 61, Text: `[R1] if gitCmdFailed { return errors.New("failed git cmd") }`},
		{Path: "internal/search/index.go", Line: 128, Text: `[R1] if err != nil { return fmt.Errorf("index failed") }`},
		{Path: "internal/search/search.go", Line: 550, Text: `[R1] GitBaseHead string ` + "`json:\"git_base_head,omitempty\"`"},
		{Path: "internal/zzz/misc.go", Line: 10, Text: `[R1] var gitX = "git"`},
		{Path: "internal/zzz/misc.go", Line: 11, Text: `[R1] return errors.New("failed")`},
		{Path: "internal/zzz/misc.go", Line: 20, Text: `[R1] // git`},
		{Path: "internal/app/search_q_test.go", Line: 171, Text: `[R2] return fmt.Errorf("git failed")`},
		{Path: "internal/search/search_test.go", Line: 122, Text: `[R2] return fmt.Errorf("git failed")`},
		{Path: "internal/app/search_q_test.go", Line: 193, Text: `[R2] if !strings.Contains(out, "git failed") { t.Fatal("git failed") }`},
		{Path: "internal/search/search_test.go", Line: 140, Text: `[R2] t.Run("git failed case", func(t *testing.T) {})`},
		{Path: "internal/search/search_test.go", Line: 188, Text: `[R2] require.Contains(t, got, "git failed")`},
		{Path: "internal/app/search_q_test.go", Line: 218, Text: `[R2] "git operation failed",`},
		{Path: "internal/search/search_test.go", Line: 201, Text: `[R2] require.Contains(t, got, "failed git")`},
		{Path: "internal/zzz/misc_test.go", Line: 5, Text: `[R2] t.Log("git")`},
		{Path: "internal/zzz/misc_test.go", Line: 6, Text: `[R2] t.Log("failed")`},
		{Path: "internal/zzz/misc_test.go", Line: 7, Text: `[R2] t.Log("git only")`},
	}

	grepEntries := []qEntry{
		{Path: "internal/app/app.go", Line: 910, Text: `[R1] return fmt.Errorf("git failed")`},
		{Path: "internal/app/git.go", Line: 45, Text: `[R1] fmt.Println("git failed")`},
		{Path: "internal/format/search.go", Line: 263, Text: `[R1] // example: "git failed"`},
		{Path: "internal/search/search.go", Line: 313, Text: `[R1] // note: "git failed" literal mode`},
		// Token-like entry that must be excluded by phrase-only grep.
		{Path: "internal/gitx/gitx.go", Line: 17, Text: `[R1] return out, fmt.Errorf("git %s failed: %w", err)`},
		{Path: "internal/app/search_q_test.go", Line: 171, Text: `[R2] return fmt.Errorf("git failed")`},
		{Path: "internal/app/search_q_test.go", Line: 194, Text: `[R2] require.Contains(t, out, "git failed")`},
		{Path: "internal/search/search_test.go", Line: 122, Text: `[R2] return fmt.Errorf("git failed")`},
		{Path: "internal/search/search_test.go", Line: 141, Text: `[R2] t.Run("git failed", func(t *testing.T) {})`},
		{Path: "internal/search/search_test.go", Line: 189, Text: `[R2] require.Equal(t, "git failed", got)`},
		{Path: "README.md", Line: 19, Text: `[R3] Example: repodex q "git failed"`},
	}

	idxExts := map[string]struct{}{
		"go": {},
	}
	lineCounter := func(string) (int, error) {
		return 0, nil
	}

	cases := []struct {
		page int
		want string
	}{
		{
			page: 1,
			want: "" +
				">hits=30 next=page:2\n" +
				">idx 1-2/20\n" +
				"-internal/app/git.go:0\n" +
				"44 [R1] const gitFailMsg = \"git failed\"\n" +
				"-internal/format/search.go:0\n" +
				"262 [R1] // \"git failed\" should be printed as a single entry\n" +
				">grep 1-10/10\n" +
				"-internal/app/app.go:0\n" +
				"910 [R1] return fmt.Errorf(\"git failed\")\n" +
				"-internal/app/git.go:0\n" +
				"45 [R1] fmt.Println(\"git failed\")\n" +
				"-internal/format/search.go:0\n" +
				"263 [R1] // example: \"git failed\"\n" +
				"-internal/search/search.go:0\n" +
				"313 [R1] // note: \"git failed\" literal mode\n" +
				"-internal/app/search_q_test.go:0\n" +
				"171 [R2] return fmt.Errorf(\"git failed\")\n" +
				"-internal/search/search_test.go:0\n" +
				"122 [R2] return fmt.Errorf(\"git failed\")\n" +
				"-README.md:0\n" +
				"19 [R3] Example: repodex q \"git failed\"\n" +
				"-internal/app/search_q_test.go:0\n" +
				"194 [R2] require.Contains(t, out, \"git failed\")\n" +
				"-internal/search/search_test.go:0\n" +
				"141 [R2] t.Run(\"git failed\", func(t *testing.T) {})\n" +
				"189 [R2] require.Equal(t, \"git failed\", got)\n",
		},
		{
			page: 2,
			want: "" +
				">hits=30 next=page:3\n" +
				">warning no exact matches left - showing only index results\n" +
				">idx 3-14/20\n" +
				"-internal/search/search.go:0\n" +
				"312 [R1] // git failed: fallback to literal scan\n" +
				"-cmd/repodex/main.go:0\n" +
				"77 [R1] case \"git\": // failed is handled elsewhere\n" +
				"-internal/app/app.go:0\n" +
				"912 [R1] log.Printf(\"git operation failed: %v\", err)\n" +
				"-internal/search/index.go:0\n" +
				"128 [R1] if err != nil { return fmt.Errorf(\"index failed\") }\n" +
				"-internal/zzz/misc.go:0\n" +
				"10 [R1] var gitX = \"git\"\n" +
				"-internal/app/search_q_test.go:0\n" +
				"193 [R2] if !strings.Contains(out, \"git failed\") { t.Fatal(\"git failed\") }\n" +
				"-internal/search/search_test.go:0\n" +
				"140 [R2] t.Run(\"git failed case\", func(t *testing.T) {})\n" +
				"-internal/zzz/misc_test.go:0\n" +
				"5 [R2] t.Log(\"git\")\n" +
				"-internal/app/app.go:0\n" +
				"940 [R1] if strings.Contains(msg, \"failed\") && strings.Contains(msg, \"git\") {}\n" +
				"-internal/app/git.go:0\n" +
				"61 [R1] if gitCmdFailed { return errors.New(\"failed git cmd\") }\n" +
				"-internal/search/search.go:0\n" +
				"550 [R1] GitBaseHead string `json:\"git_base_head,omitempty\"`\n" +
				"-internal/zzz/misc.go:0\n" +
				"11 [R1] return errors.New(\"failed\")\n" +
				">grep 0/10\n",
		},
		{
			page: 3,
			want: "" +
				">hits=30\n" +
				">warning no exact matches left - showing only index results\n" +
				">idx 15-20/20\n" +
				"-internal/zzz/misc.go:0\n" +
				"20 [R1] // git\n" +
				"-internal/search/search_test.go:0\n" +
				"188 [R2] require.Contains(t, got, \"git failed\")\n" +
				"-internal/app/search_q_test.go:0\n" +
				"218 [R2] \"git operation failed\",\n" +
				"-internal/search/search_test.go:0\n" +
				"201 [R2] require.Contains(t, got, \"failed git\")\n" +
				"-internal/zzz/misc_test.go:0\n" +
				"6 [R2] t.Log(\"failed\")\n" +
				"7 [R2] t.Log(\"git only\")\n" +
				">grep 0/10\n",
		},
	}

	for _, tc := range cases {
		out, err := renderQPage("git failed", tc.page, idxEntries, grepEntries, idxExts, nil, true, lineCounter, false, false, " ")
		if err != nil {
			t.Fatalf("render page %d: %v", tc.page, err)
		}
		if out != tc.want {
			t.Fatalf("unexpected output for page %d:\n%s", tc.page, out)
		}
	}
}

func TestRenderQPageFixtureMaxPerFile(t *testing.T) {
	idxEntries := []qEntry{
		{Path: "internal/app/app.go", Line: 34, Text: `[R1] FileCount     int   ` + "`json:\"file_count\"`"},
		{Path: "internal/app/app.go", Line: 251, Text: `[R1] if exists, err := fileExistsOk(dir); err != nil {}`},
		{Path: "internal/search/search.go", Line: 23, Text: `[R1] MaxPerFile  int`},
		{Path: "internal/search/search.go", Line: 71, Text: `[R1] maxPerFile := opts.MaxPerFile`},
		{Path: "internal/search/search.go", Line: 98, Text: `[R1] MaxPerFile:  maxPerFile,`},
		{Path: "internal/app/search_q.go", Line: 138, Text: `[R1] MaxPerFile:  0,`},
	}

	grepEntries := []qEntry{
		{Path: "internal/app/app.go", Line: 34, Text: `[R1] FileCount     int   ` + "`json:\"file_count\"`"},
		{Path: "internal/app/search_q.go", Line: 139, Text: `[R1] MaxPerFile:  0,`},
		{Path: "internal/search/search.go", Line: 24, Text: `[R1] MaxPerFile  int`},
		{Path: "internal/search/search.go", Line: 72, Text: `[R1] maxPerFile := opts.MaxPerFile`},
		{Path: "internal/search/search.go", Line: 99, Text: `[R1] MaxPerFile:  maxPerFile,`},
	}

	idxExts := map[string]struct{}{
		"go": {},
	}
	lineCounter := func(string) (int, error) {
		return 0, nil
	}

	want := "" +
		">hits=8\n" +
		">idx 1-4/4\n" +
		"-internal/app/search_q.go:0\n" +
		"138 [R1] MaxPerFile:  0,\n" +
		"-internal/search/search.go:0\n" +
		"23 [R1] MaxPerFile  int\n" +
		"71 [R1] maxPerFile := opts.MaxPerFile\n" +
		"98 [R1] MaxPerFile:  maxPerFile,\n" +
		">grep 1-4/4\n" +
		"-internal/app/search_q.go:0\n" +
		"139 [R1] MaxPerFile:  0,\n" +
		"-internal/search/search.go:0\n" +
		"24 [R1] MaxPerFile  int\n" +
		"72 [R1] maxPerFile := opts.MaxPerFile\n" +
		"99 [R1] MaxPerFile:  maxPerFile,\n"

	out, err := renderQPage("MaxPerFile", 1, idxEntries, grepEntries, idxExts, nil, true, lineCounter, false, false, " ")
	if err != nil {
		t.Fatalf("render page: %v", err)
	}
	if out != want {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestFilterEntriesByPath(t *testing.T) {
	entries := []qEntry{
		{Path: "internal/cli/parse.go", Line: 10, Text: "one"},
		{Path: "internal/app/app.go", Line: 20, Text: "two"},
		{Path: "internal/cli/parse_test.go", Line: 30, Text: "three"},
	}

	filtered := filterEntriesByPath(entries, "internal/cli")
	if len(filtered) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(filtered))
	}
	if filtered[0].Path != "internal/cli/parse.go" {
		t.Fatalf("unexpected first path %s", filtered[0].Path)
	}
	if filtered[1].Path != "internal/cli/parse_test.go" {
		t.Fatalf("unexpected second path %s", filtered[1].Path)
	}
}

func TestFilterEntriesByPaths(t *testing.T) {
	entries := []qEntry{
		{Path: "docker-compose.split.yml", Line: 1, Text: "one"},
		{Path: ".env.example", Line: 2, Text: "two"},
		{Path: "scripts/start_control_plane.sh", Line: 3, Text: "three"},
		{Path: "scripts/start_vm_bridge_agent.sh", Line: 4, Text: "four"},
		{Path: "internal/app/app.go", Line: 5, Text: "five"},
	}

	filtered := filterEntriesByPaths(entries, []string{
		"docker-compose.split.yml",
		".env.example",
		"scripts/start_control_plane.sh",
		"scripts/start_vm_bridge_agent.sh",
	})
	if len(filtered) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(filtered))
	}
	if filtered[0].Path != "docker-compose.split.yml" {
		t.Fatalf("unexpected first path %s", filtered[0].Path)
	}
	if filtered[1].Path != ".env.example" {
		t.Fatalf("unexpected second path %s", filtered[1].Path)
	}
	if filtered[2].Path != "scripts/start_control_plane.sh" {
		t.Fatalf("unexpected third path %s", filtered[2].Path)
	}
	if filtered[3].Path != "scripts/start_vm_bridge_agent.sh" {
		t.Fatalf("unexpected fourth path %s", filtered[3].Path)
	}
}

func TestNormalizePathPrefixesDotUsesCurrentDir(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "scripts")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
	})
	if err := os.Chdir(sub); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	got := normalizePathPrefixes(root, []string{"."})
	if len(got) != 1 || got[0] != "scripts" {
		t.Fatalf("unexpected prefixes: %#v", got)
	}
}

func TestGrepPhraseMatchOr(t *testing.T) {
	if !grepPhraseMatch("FilesLimit|--limit|FilesExtProvided", "FilesExtProvided  bool", false, false) {
		t.Fatalf("expected OR phrase match")
	}
	if grepPhraseMatch("FilesLimit|--limit", "FilesExtProvided", false, false) {
		t.Fatalf("unexpected OR phrase match")
	}
	if !grepPhraseMatch("^logs:|^vm_logs:", "vm_logs: tail", false, false) {
		t.Fatalf("expected anchored OR phrase match")
	}
	if grepPhraseMatch("^logs:|^vm_logs:", "x vm_logs: tail", false, false) {
		t.Fatalf("unexpected anchored match in middle of line")
	}
	if !grepPhraseMatch("^logs:\\|trace", "logs:|trace", false, false) {
		t.Fatalf("expected escaped literal pipe match")
	}
	if !grepPhraseMatch("\\^health:", "^health: ok", false, false) {
		t.Fatalf("expected escaped literal caret match")
	}
	if grepPhraseMatch("\\^health:", "health: ok", false, false) {
		t.Fatalf("unexpected match without literal caret")
	}
}

func TestNormalizeSearchQueryUnescapesParens(t *testing.T) {
	in := `run_cmd_raw\(|_get_window_ref\(|detect_status_dialog_crop\(`
	got := normalizeSearchQuery(in)
	want := "run_cmd_raw(|_get_window_ref(|detect_status_dialog_crop("
	if got != want {
		t.Fatalf("unexpected normalized query: %q", got)
	}
}

func TestWithTokensHeader(t *testing.T) {
	raw := ">hits=1\n-file.go:1\n1 hello\n"
	got, err := withTokensHeader(raw)
	if err != nil {
		t.Fatalf("withTokensHeader: %v", err)
	}
	if !strings.HasPrefix(got, ">hits=1 tokens") {
		t.Fatalf("unexpected header: %q", got)
	}
	firstLine := got[:strings.IndexByte(got, '\n')]
	tokenRaw := strings.TrimPrefix(firstLine, ">hits=1 tokens")
	tokens, err := strconv.ParseInt(tokenRaw, 10, 64)
	if err != nil {
		t.Fatalf("parse tokens from %q: %v", firstLine, err)
	}
	want, err := computeMapTokens(raw)
	if err != nil {
		t.Fatalf("computeMapTokens: %v", err)
	}
	if tokens != want {
		t.Fatalf("tokens mismatch: got %d want %d", tokens, want)
	}
}

func TestTrimSnippetBytes(t *testing.T) {
	if got := trimSnippetBytes("abcdefghijklmnopqrstuvwxyz", 10); got != "abcdefg…" {
		t.Fatalf("unexpected trimmed ascii: %q", got)
	}
	if got := trimSnippetBytes("hello", 10); got != "hello" {
		t.Fatalf("unexpected unchanged: %q", got)
	}
	if got := trimSnippetBytes("приветмир", 9); got != "при…" {
		t.Fatalf("unexpected utf8 trim: %q", got)
	}
}

func TestGrepLineSnippetCentered(t *testing.T) {
	line := strings.Repeat("a", 120) + " ready " + strings.Repeat("b", 120)
	got := grepLineSnippet("ready", line, false, false, 100)
	if !strings.Contains(got, "ready") {
		t.Fatalf("snippet must include match: %q", got)
	}
	if len(got) > 100 {
		t.Fatalf("snippet too large: %d", len(got))
	}
	if !strings.HasPrefix(got, "…") {
		t.Fatalf("expected left clip: %q", got)
	}
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("expected right clip: %q", got)
	}
}

func TestGrepLineSnippetCenteredUsesEllipsisOnBothSides(t *testing.T) {
	line := strings.Repeat("a", 120) + " hello " + strings.Repeat("b", 120)
	got := grepLineSnippet("hello", line, false, false, 80)
	if !strings.Contains(got, " hello ") {
		t.Fatalf("snippet must include match context: %q", got)
	}
	if !strings.HasPrefix(got, "…") || !strings.HasSuffix(got, "…") {
		t.Fatalf("expected centered clipping with ellipsis on both sides: %q", got)
	}
}

func TestGrepLineSnippetWordsOnly(t *testing.T) {
	line := strings.Repeat("p", 120) + " bread " + strings.Repeat("q", 120) + " ready " + strings.Repeat("z", 120)
	got := grepLineSnippet("read|ready", line, true, false, 100)
	if !strings.Contains(got, "ready") {
		t.Fatalf("words-only should center on identifier match: %q", got)
	}
	if strings.Contains(got, "bread") {
		t.Fatalf("should not center on non-identifier term: %q", got)
	}
}

func TestGrepLineSnippetOrUsesFirstMatchedTerm(t *testing.T) {
	line := strings.Repeat("x", 120) + " second " + strings.Repeat("y", 120)
	got := grepLineSnippet("first|second", line, false, false, 100)
	if !strings.Contains(got, "second") {
		t.Fatalf("expected second term to match: %q", got)
	}
}

func TestCollapseSearchDisplaySpaces(t *testing.T) {
	in := "12                          hello"
	got := collapseSearchDisplaySpaces(in)
	want := "12 … hello"
	if got != want {
		t.Fatalf("unexpected collapsed spaces:\nwant: %q\n got: %q", want, got)
	}
}

func TestOrderStreamUsesScoreBoostWithinBucket(t *testing.T) {
	entries := []qEntry{
		{Path: "b.go", Line: 10, Text: `[R1] MaxPerFile int`},
		{Path: "a.go", Line: 10, Text: `[R1] MaxPerFile int`},
	}
	idxExts := map[string]struct{}{"go": {}}

	gotNoBoost := orderStream("MaxPerFile", entries, idxExts, nil)
	if len(gotNoBoost) != 2 || gotNoBoost[0].Path != "a.go" {
		t.Fatalf("expected lexical order without boost, got %#v", gotNoBoost)
	}

	gotBoost := orderStream("MaxPerFile", entries, idxExts, map[string]float64{"b.go": 10})
	if len(gotBoost) != 2 || gotBoost[0].Path != "b.go" {
		t.Fatalf("expected boosted path first, got %#v", gotBoost)
	}
}

func TestSearchScoreBoostsHotOnlyReordersWithinBucket(t *testing.T) {
	root := t.TempDir()
	oldNow := hotNowUnix
	defer func() { hotNowUnix = oldNow }()
	hotNowUnix = func() int64 { return 10_000 }

	recordHotAccess(root, "b.go", hotEventRead)
	entries := []qEntry{
		{Path: "a.go", Line: 10, Text: `[R1] MaxPerFile int`},
		{Path: "b.go", Line: 10, Text: `[R1] MaxPerFile int`},
	}
	idxExts := map[string]struct{}{"go": {}}

	boosts := searchScoreBoosts(root, entries, nil)
	if boosts["b.go"] <= 0 {
		t.Fatalf("expected hot boost for b.go, got %#v", boosts)
	}
	if boosts["a.go"] != 0 {
		t.Fatalf("unexpected boost for a.go: %#v", boosts)
	}

	ordered := orderStream("MaxPerFile", entries, idxExts, boosts)
	if ordered[0].Path != "b.go" {
		t.Fatalf("expected hot-only boosted file first, got %#v", ordered)
	}
}

func TestSearchScoreBoostsPopOnlyReordersWithinBucket(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		t.Fatalf("mkdir .repodex: %v", err)
	}
	if err := savePopularity(root, popularityMeta{Version: popularitySchema}, popularityData{
		Version: popularitySchema,
		Scores:  map[string]uint64{"b.go": 10},
	}); err != nil {
		t.Fatalf("savePopularity: %v", err)
	}
	entries := []qEntry{
		{Path: "a.go", Line: 10, Text: `[R1] MaxPerFile int`},
		{Path: "b.go", Line: 10, Text: `[R1] MaxPerFile int`},
	}
	idxExts := map[string]struct{}{"go": {}}

	boosts := searchScoreBoosts(root, entries, nil)
	wantBoost := float64(10) * hotPopWeight
	if boosts["b.go"] != wantBoost {
		t.Fatalf("unexpected pop boost for b.go: got %v want %v", boosts["b.go"], wantBoost)
	}

	ordered := orderStream("MaxPerFile", entries, idxExts, boosts)
	if ordered[0].Path != "b.go" {
		t.Fatalf("expected pop-only boosted file first, got %#v", ordered)
	}
}

func TestSearchScoreBoostsHotAndPopCombine(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		t.Fatalf("mkdir .repodex: %v", err)
	}
	if err := savePopularity(root, popularityMeta{Version: popularitySchema}, popularityData{
		Version: popularitySchema,
		Scores:  map[string]uint64{"b.go": 10},
	}); err != nil {
		t.Fatalf("savePopularity: %v", err)
	}
	oldNow := hotNowUnix
	defer func() { hotNowUnix = oldNow }()
	hotNowUnix = func() int64 { return 20_000 }
	recordHotAccess(root, "b.go", hotEventRead)

	entries := []qEntry{
		{Path: "a.go", Line: 10, Text: `[R1] MaxPerFile int`},
		{Path: "b.go", Line: 10, Text: `[R1] MaxPerFile int`},
	}
	idxExts := map[string]struct{}{"go": {}}

	boosts := searchScoreBoosts(root, entries, nil)
	popOnly := float64(10) * hotPopWeight
	if boosts["b.go"] <= popOnly {
		t.Fatalf("expected hot+pop boost greater than pop-only (%v), got %v", popOnly, boosts["b.go"])
	}

	ordered := orderStream("MaxPerFile", entries, idxExts, boosts)
	if ordered[0].Path != "b.go" {
		t.Fatalf("expected hot+pop boosted file first, got %#v", ordered)
	}
}

func TestRenderQPageClipsLongIdxLineAroundMatch(t *testing.T) {
	longPrefix := strings.Repeat("x", 140)
	idxEntries := []qEntry{
		{Path: "a.go", Line: 12, Text: longPrefix + " hello"},
	}
	idxExts := map[string]struct{}{"go": {}}
	lineCounter := func(string) (int, error) { return 0, nil }

	out, err := renderQPage("hello", 1, idxEntries, nil, idxExts, nil, true, lineCounter, false, false, " ")
	if err != nil {
		t.Fatalf("renderQPage: %v", err)
	}
	if !strings.Contains(out, "hello") {
		t.Fatalf("expected output to contain match: %s", out)
	}
	if !strings.Contains(out, "…") || !strings.Contains(out, " hello") {
		t.Fatalf("expected idx line to be clipped near end match: %s", out)
	}
}

func TestFirstRenderedSearchPath(t *testing.T) {
	out := strings.Join([]string{
		">hits=2 next=page:2",
		">warning no exact matches left - showing only index results",
		">idx 1-2/2",
		"-internal/app/app.go:123",
		"1 foo",
		"-internal/app/hot.go:456",
		"2 bar",
		">grep 0/0",
		"",
	}, "\n")
	if got := firstRenderedSearchPath(out); got != "internal/app/app.go" {
		t.Fatalf("firstRenderedSearchPath=%q", got)
	}
}

func TestPreferOneHitPerFilePreservesFirstThenRemainder(t *testing.T) {
	in := []qEntry{
		{Path: "a.go", Line: 1},
		{Path: "a.go", Line: 2},
		{Path: "b.go", Line: 3},
		{Path: "c.go", Line: 4},
		{Path: "b.go", Line: 5},
		{Path: "a.go", Line: 6},
	}
	got := preferOneHitPerFile(in)
	want := []qEntry{
		{Path: "a.go", Line: 1},
		{Path: "b.go", Line: 3},
		{Path: "c.go", Line: 4},
		{Path: "a.go", Line: 2},
		{Path: "b.go", Line: 5},
		{Path: "a.go", Line: 6},
	}
	if len(got) != len(want) {
		t.Fatalf("len(got)=%d len(want)=%d", len(got), len(want))
	}
	for i := range want {
		if got[i].Path != want[i].Path || got[i].Line != want[i].Line {
			t.Fatalf("entry %d mismatch: got=%+v want=%+v full=%+v", i, got[i], want[i], got)
		}
	}
}

func TestRenderQPagePrefersUniqueFilesOnEarlyPageThenShowsRemainders(t *testing.T) {
	makeGrep := func(path string, line uint32) qEntry {
		return qEntry{Path: path, Line: line, Text: `return "git failed"`}
	}
	grepEntries := []qEntry{
		makeGrep("a.go", 1),
		makeGrep("a.go", 2),
		makeGrep("a.go", 3),
		makeGrep("a.go", 4),
		makeGrep("a.go", 5),
		makeGrep("a.go", 6),
		makeGrep("a.go", 7),
		makeGrep("a.go", 8),
		makeGrep("a.go", 9),
		makeGrep("a.go", 10),
		makeGrep("b.go", 1),
		makeGrep("c.go", 1),
		makeGrep("d.go", 1),
		makeGrep("e.go", 1),
		makeGrep("f.go", 1),
		makeGrep("g.go", 1),
	}
	idxExts := map[string]struct{}{"go": {}}
	lineCounter := func(string) (int, error) { return 0, nil }

	out1, err := renderQPage("git failed", 1, nil, grepEntries, idxExts, nil, true, lineCounter, false, false, " ")
	if err != nil {
		t.Fatalf("renderQPage page1: %v", err)
	}
	// Page 1 grep quota is 10; breadth-first should include g.go before a.go line 4/5/6 spillover.
	for _, p := range []string{"-a.go:0", "-b.go:0", "-c.go:0", "-d.go:0", "-e.go:0", "-f.go:0", "-g.go:0"} {
		if !strings.Contains(out1, p) {
			t.Fatalf("page1 expected unique file header %s:\n%s", p, out1)
		}
	}
	if strings.Contains(out1, "10 return \"git failed\"") {
		t.Fatalf("page1 should not include deepest a.go remainder hit before unique files:\n%s", out1)
	}

	out2, err := renderQPage("git failed", 2, nil, grepEntries, idxExts, nil, true, lineCounter, false, false, " ")
	if err != nil {
		t.Fatalf("renderQPage page2: %v", err)
	}
	// Remaining hits should appear on later page(s), including a.go follow-up lines.
	for _, line := range []string{"9 return \"git failed\"", "10 return \"git failed\""} {
		if !strings.Contains(out2, line) {
			t.Fatalf("page2 expected remainder line %q:\n%s", line, out2)
		}
	}
}
