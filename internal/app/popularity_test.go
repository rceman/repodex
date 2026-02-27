package app

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/store"
)

func TestRunPopularitySyncLifecycle(t *testing.T) {
	root := initPopularityGitRepo(t)
	writeAndCommit(t, root, "a.txt", "a1\n", "commit a")

	full, err := runPopularitySync(root)
	if err != nil {
		t.Fatalf("sync full: %v", err)
	}
	if full.Mode != "full" {
		t.Fatalf("expected full mode, got %q", full.Mode)
	}
	if full.Head == "" {
		t.Fatalf("expected head")
	}
	meta1, data1, err := loadPopularity(root)
	if err != nil {
		t.Fatalf("loadPopularity: %v", err)
	}
	if meta1.LastProcessedCommit == "" {
		t.Fatalf("missing last processed commit")
	}
	if data1.Scores["a.txt"] == 0 {
		t.Fatalf("expected score for a.txt, got %#v", data1.Scores)
	}

	noop, err := runPopularitySync(root)
	if err != nil {
		t.Fatalf("sync noop: %v", err)
	}
	if noop.Mode != "noop" {
		t.Fatalf("expected noop mode, got %q", noop.Mode)
	}

	writeAndCommit(t, root, "b.txt", "b1\n", "commit b")
	writeAndCommit(t, root, "a.txt", "a2\n", "commit a2")
	incremental, err := runPopularitySync(root)
	if err != nil {
		t.Fatalf("sync incremental: %v", err)
	}
	if incremental.Mode != "incremental" {
		t.Fatalf("expected incremental mode, got %q", incremental.Mode)
	}
	_, data2, err := loadPopularity(root)
	if err != nil {
		t.Fatalf("loadPopularity: %v", err)
	}
	if data2.Scores["b.txt"] == 0 {
		t.Fatalf("expected score for b.txt after incremental sync")
	}
	if data2.Scores["a.txt"] <= data1.Scores["a.txt"] {
		t.Fatalf("expected a.txt score to increase: before=%d after=%d", data1.Scores["a.txt"], data2.Scores["a.txt"])
	}
}

func TestRunPopularitySyncRebuildOnNonAncestor(t *testing.T) {
	root := initPopularityGitRepo(t)
	writeAndCommit(t, root, "a.txt", "a1\n", "commit a")
	commitA := gitOutput(t, root, "rev-parse", "HEAD")
	writeAndCommit(t, root, "b.txt", "b1\n", "commit b")

	full, err := runPopularitySync(root)
	if err != nil {
		t.Fatalf("sync full: %v", err)
	}
	if full.Mode != "full" {
		t.Fatalf("expected full mode, got %q", full.Mode)
	}

	runGit(t, root, "reset", "--hard", commitA)
	writeAndCommit(t, root, "c.txt", "c1\n", "commit c")
	rebuild, err := runPopularitySync(root)
	if err != nil {
		t.Fatalf("sync rebuild: %v", err)
	}
	if rebuild.Mode != "full" {
		t.Fatalf("expected full rebuild mode, got %q", rebuild.Mode)
	}

	_, data, err := loadPopularity(root)
	if err != nil {
		t.Fatalf("loadPopularity: %v", err)
	}
	if data.Scores["c.txt"] == 0 {
		t.Fatalf("expected c.txt score after rebuild")
	}
	if _, ok := data.Scores["b.txt"]; ok {
		t.Fatalf("expected b.txt to be absent after non-ancestor rebuild, got scores=%#v", data.Scores)
	}
}

func TestRunPopularityOutputPaging(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		t.Fatalf("mkdir .repodex: %v", err)
	}
	meta := popularityMeta{
		Version:             popularitySchema,
		LastProcessedCommit: "1234567890abcdef",
		LastSyncUnix:        111,
	}
	data := popularityData{
		Version: popularitySchema,
		Scores:  map[string]uint64{},
	}
	for i := 1; i <= 25; i++ {
		data.Scores[fmt.Sprintf("file_%02d.go", i)] = uint64(100 - i)
	}
	if err := savePopularity(root, meta, data); err != nil {
		t.Fatalf("savePopularity: %v", err)
	}

	out1, err := captureStdout(t, func() error { return runPopularity(root, "", 1) })
	if err != nil {
		t.Fatalf("runPopularity page1: %v", err)
	}
	if !strings.Contains(out1, ">popularity hits=25 show=1-20/25") {
		t.Fatalf("unexpected page1 header:\n%s", out1)
	}
	if !strings.Contains(out1, "next=page:2") {
		t.Fatalf("expected next=page:2 in page1 header:\n%s", out1)
	}
	if !strings.Contains(out1, "99 file_01.go\n") {
		t.Fatalf("expected top entry on page1:\n%s", out1)
	}
	if strings.Contains(out1, "file_25.go") {
		t.Fatalf("did not expect page2 entry on page1:\n%s", out1)
	}

	out2, err := captureStdout(t, func() error { return runPopularity(root, "", 2) })
	if err != nil {
		t.Fatalf("runPopularity page2: %v", err)
	}
	if !strings.Contains(out2, ">popularity hits=25 show=21-25/25") {
		t.Fatalf("unexpected page2 header:\n%s", out2)
	}
	if strings.Contains(out2, "next=page:3") {
		t.Fatalf("did not expect next page on page2:\n%s", out2)
	}
	if !strings.Contains(out2, "75 file_25.go\n") {
		t.Fatalf("expected last entry on page2:\n%s", out2)
	}
}

func TestParseGitHistoryTouchesRecencyAndChurnDampening(t *testing.T) {
	now := int64(1_700_000_000)
	raw := strings.Join([]string{
		"__COMMIT__:aaa:" + fmt.Sprint(now-3600), // recent, single-file
		"a.txt",
		"",
		"__COMMIT__:bbb:" + fmt.Sprint(now-3600), // recent, churny commit
		"b1.txt",
		"b2.txt",
		"b3.txt",
		"b4.txt",
		"b5.txt",
		"b6.txt",
		"b7.txt",
		"b8.txt",
		"b9.txt",
		"b10.txt",
		"",
		"__COMMIT__:ccc:" + fmt.Sprint(now-86400*400), // old, single-file
		"old.txt",
		".repodex/cache.bin",
		"old.txt", // duplicate in same commit should not double count
		"",
	}, "\n")

	scores := parseGitHistoryTouches(raw, now)
	if scores["a.txt"] == 0 || scores["old.txt"] == 0 {
		t.Fatalf("expected scores for recent and old files: %#v", scores)
	}
	if scores["a.txt"] <= scores["old.txt"] {
		t.Fatalf("expected recent commit score > old commit score: recent=%d old=%d", scores["a.txt"], scores["old.txt"])
	}
	if scores["b1.txt"] >= scores["a.txt"] {
		t.Fatalf("expected churn-dampened per-file score < single-file recent score: b1=%d a=%d", scores["b1.txt"], scores["a.txt"])
	}
	if _, ok := scores[".repodex/cache.bin"]; ok {
		t.Fatalf("did not expect .repodex path in scores: %#v", scores)
	}
}

func TestParseGitHistoryTouchesNameStatusRenameAware(t *testing.T) {
	now := int64(1_700_000_000)
	raw := strings.Join([]string{
		"__COMMIT__:aaa:" + fmt.Sprint(now-100),
		"M\tinternal/app/app.go",
		"R100\told/name.go\tnew/name.go",
		"C100\tsrc/a.go\tsrc/b.go",
		"D\tdeleted.go",
		".repodex/cache.bin", // legacy-style fallback path line should still be ignored
		"",
	}, "\n")

	scores := parseGitHistoryTouches(raw, now)
	if scores["internal/app/app.go"] == 0 {
		t.Fatalf("expected M path to be counted: %#v", scores)
	}
	if scores["new/name.go"] == 0 {
		t.Fatalf("expected rename destination to be counted: %#v", scores)
	}
	if scores["src/b.go"] == 0 {
		t.Fatalf("expected copy destination to be counted: %#v", scores)
	}
	if _, ok := scores["old/name.go"]; ok {
		t.Fatalf("did not expect rename source path score: %#v", scores)
	}
	if _, ok := scores["deleted.go"]; ok {
		t.Fatalf("did not expect deleted path score: %#v", scores)
	}
}

func TestRunPopularitySyncNoopPruneIsTimeGated(t *testing.T) {
	root := initPopularityGitRepo(t)
	writeAndCommit(t, root, "a.txt", "a1\n", "commit a")

	oldNow := popularityNowUnix
	defer func() { popularityNowUnix = oldNow }()
	now := int64(10_000)
	popularityNowUnix = func() int64 { return now }

	if _, err := runPopularitySync(root); err != nil {
		t.Fatalf("sync full: %v", err)
	}
	meta, data, err := loadPopularity(root)
	if err != nil {
		t.Fatalf("loadPopularity: %v", err)
	}
	data.Scores["missing.txt"] = 123
	meta.LastPruneUnix = now
	if err := savePopularity(root, meta, data); err != nil {
		t.Fatalf("savePopularity: %v", err)
	}

	if _, err := runPopularitySync(root); err != nil {
		t.Fatalf("sync noop gated: %v", err)
	}
	_, gated, err := loadPopularity(root)
	if err != nil {
		t.Fatalf("loadPopularity gated: %v", err)
	}
	if _, ok := gated.Scores["missing.txt"]; !ok {
		t.Fatalf("expected missing.txt to remain within prune gate")
	}

	now += popularityPruneEveryS + 1
	if _, err := runPopularitySync(root); err != nil {
		t.Fatalf("sync noop prune: %v", err)
	}
	_, pruned, err := loadPopularity(root)
	if err != nil {
		t.Fatalf("loadPopularity pruned: %v", err)
	}
	if _, ok := pruned.Scores["missing.txt"]; ok {
		t.Fatalf("expected missing.txt pruned after gate interval")
	}
}

func TestLoadPopularityMigratesFromBlobKV(t *testing.T) {
	root := t.TempDir()
	meta := popularityMeta{
		Version:             popularitySchema,
		LastProcessedCommit: "abc123",
		LastSyncUnix:        10,
		LastPruneUnix:       9,
	}
	data := popularityData{
		Version: popularitySchema,
		Scores:  map[string]uint64{"a.go": 7, "b.go": 2},
	}
	metaRaw, _ := json.Marshal(meta)
	dataRaw, _ := json.Marshal(data)
	dbPath := store.SQLitePath(root)
	if err := store.SQLitePut(dbPath, popularitySQLiteBucket, popularityMetaKey, metaRaw); err != nil {
		t.Fatalf("seed meta blob: %v", err)
	}
	if err := store.SQLitePut(dbPath, popularitySQLiteBucket, popularityDataKey, dataRaw); err != nil {
		t.Fatalf("seed data blob: %v", err)
	}

	gotMeta, gotData, err := loadPopularity(root)
	if err != nil {
		t.Fatalf("loadPopularity: %v", err)
	}
	if gotMeta.LastProcessedCommit != meta.LastProcessedCommit || gotData.Scores["a.go"] != 7 {
		t.Fatalf("unexpected migrated popularity data: meta=%#v data=%#v", gotMeta, gotData)
	}
	// Second load should come from tables and still match.
	gotMeta2, gotData2, err := loadPopularity(root)
	if err != nil {
		t.Fatalf("loadPopularity second: %v", err)
	}
	if gotMeta2.LastProcessedCommit != meta.LastProcessedCommit || gotData2.Scores["b.go"] != 2 {
		t.Fatalf("unexpected table-backed popularity data: meta=%#v data=%#v", gotMeta2, gotData2)
	}
}

func TestLoadPopularityIgnoresCorruptBlobFallback(t *testing.T) {
	root := t.TempDir()
	dbPath := store.SQLitePath(root)
	if err := store.SQLitePut(dbPath, popularitySQLiteBucket, popularityMetaKey, []byte("{")); err != nil {
		t.Fatalf("seed corrupt meta blob: %v", err)
	}
	if err := store.SQLitePut(dbPath, popularitySQLiteBucket, popularityDataKey, []byte("{")); err != nil {
		t.Fatalf("seed corrupt data blob: %v", err)
	}

	meta, data, err := loadPopularity(root)
	if err != nil {
		t.Fatalf("loadPopularity with corrupt blob: %v", err)
	}
	if meta.Version != popularitySchema {
		t.Fatalf("expected default meta version, got %#v", meta)
	}
	if len(data.Scores) != 0 {
		t.Fatalf("expected empty scores from corrupt blob fallback, got %#v", data.Scores)
	}
}

func initPopularityGitRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGit(t, root, "init")
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "config", "user.name", "Test User")
	return root
}

func writeAndCommit(t *testing.T, root, rel, content, msg string) {
	t.Helper()
	full := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
	runGit(t, root, "add", rel)
	runGit(t, root, "commit", "-m", msg)
}

func gitOutput(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return strings.TrimSpace(string(out))
}
