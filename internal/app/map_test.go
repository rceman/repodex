package app

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

func TestRunMap(t *testing.T) {
	root := t.TempDir()
	writeMapFixtureFiles(t, root)
	writeMapIndex(t, root)

	out, err := captureStdout(t, func() error {
		return runMap(root, "original", "")
	})
	if err != nil {
		t.Fatalf("run map: %v", err)
	}

	tokens := mapExpectedTokens(t, root, expectedMapOutput())
	expected := expectedMapSnapshotOutputFrom(expectedMapOutput(), tokens)
	if out != expected {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestNormalizeMapPathDot(t *testing.T) {
	if got := normalizeMapPath("."); got != "" {
		t.Fatalf("dot scope should normalize to empty scope, got %q", got)
	}
}

func TestRunMapCompact(t *testing.T) {
	root := t.TempDir()
	writeMapFixtureFiles(t, root)
	writeMapIndex(t, root)

	out, err := captureStdout(t, func() error {
		return runMap(root, "compact", "")
	})
	if err != nil {
		t.Fatalf("run map: %v", err)
	}

	tokens := mapExpectedTokens(t, root, expectedMapOutputCompact())
	expected := expectedMapSnapshotOutputFrom(expectedMapOutputCompact(), tokens)
	if out != expected {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestRunMapSnapshotCreatesFile(t *testing.T) {
	root := t.TempDir()
	writeMapFixtureFiles(t, root)
	writeMapIndex(t, root)

	out, err := captureStdout(t, func() error {
		return runMapSnapshot(root, "original", "")
	})
	if err != nil {
		t.Fatalf("run map snapshot: %v", err)
	}
	tokens := mapExpectedTokens(t, root, expectedMapOutput())
	if out != expectedMapSnapshotOutputFrom(expectedMapOutput(), tokens) {
		t.Fatalf("unexpected output:\n%s", out)
	}

	data, err := os.ReadFile(store.MapSnapshotPath(root))
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	if string(data) != expectedMapOutput() {
		t.Fatalf("unexpected snapshot contents:\n%s", string(data))
	}
}

func TestRunMapSnapshotHonorsIgnore(t *testing.T) {
	root := t.TempDir()
	writeMapFile(t, root, "codex_schemas/ts/v2/Account.ts", "export interface Account {}\n")
	writeMapFile(t, root, "src/keep.ts", "export const keep = true;\n")
	writeMapFile(t, root, ".gitignore", "codex_schemas/\n")
	writeMapFile(t, root, ".repodex.ignore", "codex_schemas/\n")
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"ts_js"}}); err != nil {
		t.Fatalf("write config: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "codex_schemas/ts/v2/Account.ts"},
		{FileID: 2, Path: "src/keep.ts"},
	}
	writeIndexEntries(t, root, files)

	out, err := captureStdout(t, func() error {
		return runMapSnapshot(root, "compact", "")
	})
	if err != nil {
		t.Fatalf("run map snapshot: %v", err)
	}
	if strings.Contains(out, "codex_schemas/ts/v2/Account.ts") {
		t.Fatalf("expected ignored path to be excluded, got:\n%s", out)
	}
	if !strings.Contains(out, "src/keep.ts") {
		t.Fatalf("expected kept path to be included, got:\n%s", out)
	}
}

func TestRunMapSnapshotSyncDiffAndAdvance(t *testing.T) {
	root := t.TempDir()
	writeSnapshotRepo(t, root, snapshotInitialLines())

	out, err := captureStdout(t, func() error {
		return runMapSnapshot(root, "original", "")
	})
	if err != nil {
		t.Fatalf("run map snapshot: %v", err)
	}
	tokens := mapExpectedTokens(t, root, expectedSnapshotMapOutput())
	if out != expectedMapSnapshotOutputFrom(expectedSnapshotMapOutput(), tokens) {
		t.Fatalf("unexpected output:\n%s", out)
	}

	writeSnapshotRepo(t, root, snapshotUpdatedLines())
	diffOut, err := captureStdout(t, func() error {
		return runMapSnapshotSync(root, "original", "", false)
	})
	if err != nil {
		t.Fatalf("run map snapshot sync: %v", err)
	}
	expectedDiff := "" +
		"@@ -internal/app/app.go\n" +
		"~ 18-19 func B\n" +
		"+ 6-7 func C\n" +
		"+ lines=19\n"
	if diffOut != expectedDiff {
		t.Fatalf("unexpected diff:\n%s", diffOut)
	}

	secondDiff, err := captureStdout(t, func() error {
		return runMapSnapshotSync(root, "original", "", false)
	})
	if err != nil {
		t.Fatalf("run map snapshot sync: %v", err)
	}
	if secondDiff != "" {
		t.Fatalf("expected no diff output, got %q", secondDiff)
	}
}

func TestRunMapSnapshotSyncAddsFunctionAfterSync(t *testing.T) {
	root := t.TempDir()
	writeSnapshotRepo(t, root, snapshotInitialLines())

	if _, err := captureStdout(t, func() error {
		return runMapSnapshot(root, "original", "")
	}); err != nil {
		t.Fatalf("run map snapshot: %v", err)
	}
	if out, err := captureStdout(t, func() error {
		return runMapSnapshotSync(root, "original", "", false)
	}); err != nil {
		t.Fatalf("run map snapshot sync: %v", err)
	} else if out != "" {
		t.Fatalf("expected no diff output, got %q", out)
	}

	updated := snapshotInitialLines()
	if len(updated) < 20 {
		t.Fatalf("expected snapshot lines length, got %d", len(updated))
	}
	updated[17] = "func Z() {"
	updated[18] = "}"
	writeSnapshotRepo(t, root, updated)

	diffOut, err := captureStdout(t, func() error {
		return runMapSnapshotSync(root, "original", "", false)
	})
	if err != nil {
		t.Fatalf("run map snapshot sync: %v", err)
	}
	if strings.Contains(diffOut, "run `repodex map` ; broken sync") {
		t.Fatalf("unexpected broken sync warning:\n%s", diffOut)
	}
	if !strings.Contains(diffOut, "+ 18-19 func Z") {
		t.Fatalf("expected new function in diff:\n%s", diffOut)
	}
}

func TestRunMapSnapshotSyncMarkers(t *testing.T) {
	root := t.TempDir()
	initial := "" +
		"export function paramUpdatedFunc(demo: string) { return 1; }\n" +
		"export function removedFunc() { return 0; }\n" +
		"export function movedFunc() { return 2; }\n" +
		"export function unchangedFunc() { return 3; }\n"
	writeTSMapRepo(t, root, initial)

	if _, err := captureStdout(t, func() error {
		return runMapSnapshot(root, "original", "")
	}); err != nil {
		t.Fatalf("run map snapshot: %v", err)
	}

	updated := "" +
		"export function paramUpdatedFunc(banana: string) { return 1; }\n" +
		"export function movedFunc() { return 2; }\n" +
		"// inserted comment to shift ranges\n" +
		"export function unchangedFunc() { return 3; }\n" +
		"export function addedFunc(qwe: string, xxx: number) { return 4; }\n"
	writeTSMapRepo(t, root, updated)

	diffOut, err := captureStdout(t, func() error {
		return runMapSnapshotSync(root, "original", "", false)
	})
	if err != nil {
		t.Fatalf("run map snapshot sync: %v", err)
	}
	if strings.Contains(diffOut, "run `repodex map` ; broken sync") {
		t.Fatalf("unexpected broken sync warning:\n%s", diffOut)
	}
	if !strings.Contains(diffOut, "= ") || !strings.Contains(diffOut, "paramUpdatedFunc") ||
		!strings.Contains(diffOut, "+banana string") || !strings.Contains(diffOut, "-demo string") {
		t.Fatalf("expected signature change diff:\n%s", diffOut)
	}
	if !strings.Contains(diffOut, "- ") || !strings.Contains(diffOut, "removedFunc") {
		t.Fatalf("expected removed func diff:\n%s", diffOut)
	}
	if !strings.Contains(diffOut, "+ ") || !strings.Contains(diffOut, "addedFunc") {
		t.Fatalf("expected added func diff:\n%s", diffOut)
	}
	if !strings.Contains(diffOut, "~ ") || !strings.Contains(diffOut, "movedFunc") {
		t.Fatalf("expected moved func diff:\n%s", diffOut)
	}
}

func TestRunMapSnapshotSyncCommentShift(t *testing.T) {
	root := t.TempDir()
	initial := []string{
		"package app",
		"",
		"func A() {",
		"}",
		"",
		"func B() {",
		"}",
		"",
		"func C() {",
		"}",
		"",
		"func D() {",
		"}",
	}
	writeSnapshotRepo(t, root, initial)

	if _, err := captureStdout(t, func() error {
		return runMapSnapshot(root, "original", "")
	}); err != nil {
		t.Fatalf("run map snapshot: %v", err)
	}

	updated := []string{
		"package app",
		"",
		"func A() {",
		"}",
		"",
		"func B() {",
		"}",
		"",
		"// inserted comment",
		"func C() {",
		"}",
		"",
		"func D() {",
		"}",
	}
	writeSnapshotRepo(t, root, updated)

	diffOut, err := captureStdout(t, func() error {
		return runMapSnapshotSync(root, "original", "", false)
	})
	if err != nil {
		t.Fatalf("run map snapshot sync: %v", err)
	}
	if strings.Contains(diffOut, "run `repodex map` ; broken sync") {
		t.Fatalf("unexpected broken sync warning:\n%s", diffOut)
	}
	if !strings.Contains(diffOut, "~ ") {
		t.Fatalf("expected moved entries in diff:\n%s", diffOut)
	}
}

func TestRunMapSnapshotSyncMissingSnapshot(t *testing.T) {
	root := t.TempDir()
	writeSnapshotRepo(t, root, snapshotInitialLines())

	out, err := captureStdout(t, func() error {
		return runMapSnapshotSync(root, "original", "", false)
	})
	if err != nil {
		t.Fatalf("run map snapshot sync: %v", err)
	}
	if out != "" {
		t.Fatalf("expected no output, got %q", out)
	}
	data, err := os.ReadFile(store.MapSnapshotPath(root))
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}
	if string(data) != expectedSnapshotMapOutput() {
		t.Fatalf("unexpected snapshot contents:\n%s", string(data))
	}
}

func TestRunMapSnapshotSyncBrokenSyncGuard(t *testing.T) {
	root := t.TempDir()
	writeMapFixtureFiles(t, root)
	writeMapIndex(t, root)

	snapshot := "" +
		"-internal/app/app.go:20\n" +
		"1-2 func A()\n" +
		"3-4 func B()\n" +
		"5-6 func C()\n" +
		"7-8 func D()\n" +
		"9-10 func E()\n" +
		"11-12 func F()\n" +
		"13-14 func G()\n" +
		"15-16 func H()\n" +
		"17-18 func I()\n" +
		"19-20 func J()\n"
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		t.Fatalf("mkdir store: %v", err)
	}
	if err := os.WriteFile(store.MapSnapshotPath(root), []byte(snapshot), 0o644); err != nil {
		t.Fatalf("write snapshot: %v", err)
	}

	out, err := captureStdout(t, func() error {
		return runMapSnapshotSync(root, "original", "", false)
	})
	if err != nil {
		t.Fatalf("run map snapshot sync: %v", err)
	}
	if out != "run `repodex map` ; broken sync\n" {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestRunMapSnapshotScopedPathSync(t *testing.T) {
	root := t.TempDir()
	writeMapFile(t, root, "app/ui/button.ts", "export function Button() { return null; }\n")
	writeMapFile(t, root, "app/other/skip.ts", "export const Skip = () => null;\n")
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"ts_js"}}); err != nil {
		t.Fatalf("write config: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "app/ui/button.ts"},
		{FileID: 2, Path: "app/other/skip.ts"},
	}
	writeIndexEntries(t, root, files)

	out, err := captureStdout(t, func() error {
		return runMapSnapshot(root, "compact", "app/ui")
	})
	if err != nil {
		t.Fatalf("run map snapshot: %v", err)
	}
	if strings.Contains(out, "app/other/skip.ts") {
		t.Fatalf("unexpected non-scoped file in snapshot output:\n%s", out)
	}
	if !strings.Contains(out, "app/ui/button.ts") {
		t.Fatalf("expected scoped file in snapshot output:\n%s", out)
	}

	writeMapFile(t, root, "app/ui/button.ts", "export function Button() { return 1; }\nexport function Extra() { return 2; }\n")
	diffOut, err := captureStdout(t, func() error {
		return runMapSnapshotSync(root, "compact", "app/ui", false)
	})
	if err != nil {
		t.Fatalf("run map snapshot sync: %v", err)
	}
	if diffOut == "" {
		t.Fatalf("expected diff output for scoped snapshot sync")
	}
	if strings.Contains(diffOut, "app/other/skip.ts") {
		t.Fatalf("unexpected non-scoped file in diff output:\n%s", diffOut)
	}
}

func writeMapFixtureFiles(t *testing.T, root string) {
	t.Helper()
	writeMapFile(t, root, "internal/app/app.go", "package app\n\ntype StatusResponse struct {\n\tIndexed bool\n}\n\nfunc Run(args []string) int {\n\treturn 0\n}\n")
	writeMapFile(t, root, "internal/app/files.go", "package app\n\nfunc normalizeGlob(glob string) string {\n\treturn glob\n}\n")
	writeMapFile(t, root, "internal/app/app_test.go", "package app\n\nimport \"testing\"\n\nfunc TestRun(t *testing.T) {\n\t_ = t\n}\n")
	writeMapFile(t, root, "internal/app/sample.php", "<?php\nnamespace Sample;\n\nclass Foo {\n\tpublic function Bar($x) {\n\t}\n}\n\nfunction Top($a, $b) {\n}\n")
	writeMapFile(t, root, "internal/app/sample.py", "class Foo:\n    def Bar(self, x):\n        return x\n\ndef Top(a, b):\n    return a + b\n")
	writeMapFile(t, root, "internal/app/sample.rs", "struct Foo {\n    value: i32,\n}\n\nfn top(x: i32) -> i32 {\n    x\n}\n")
	writeMapFile(t, root, "internal/app/sample.svelte", "<script>\n  export let name;\n  function greet() {\n  }\n</script>\n\n<div id=\"hero\" class=\"title\" on:click={greet} placeholder=\"Hello world\">\n</div>\n\n<style>\n  .title {\n  }\n</style>\n")
	writeMapFile(t, root, "internal/app/sample.ts", "import type { EditorPosition, EditorSelection } from \"./editor_renderer\";\n\nexport function comparePosition(a: EditorPosition, b: EditorPosition): number {\n  if (a.line !== b.line) {\n    return a.line - b.line;\n  }\n  return a.col_utf16 - b.col_utf16;\n}\n\nexport function normalizeSelection(selection: EditorSelection) {\n  const order = comparePosition(selection.anchor, selection.focus);\n  if (order <= 0) {\n    return {\n      start: selection.anchor,\n      end: selection.focus,\n      isEmpty: order === 0,\n    };\n  }\n  return {\n    start: selection.focus,\n    end: selection.anchor,\n    isEmpty: false,\n  };\n}\n\nexport function lineUtf16Length(text: string): number {\n  let length = 0;\n  for (const ch of text) {\n    length += ch.length;\n  }\n  return length;\n}\n\nexport function clampColUtf16(text: string, col_utf16: number): number {\n  return Math.max(0, Math.min(col_utf16, lineUtf16Length(text)));\n}\n")
	writeMapFile(t, root, "go.mod", "module example.com/testrepo\n\ngo 1.22\n")
	writeMapFile(t, root, "vendor/lib.php", "<?php\nfunction Vendor() {}\n")
}

func writeMapFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	fullPath := pathJoin(root, relPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func writeMapIndex(t *testing.T, root string) {
	t.Helper()
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"go"}}); err != nil {
		t.Fatalf("write config: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 2, Path: "internal/app/app.go"},
		{FileID: 1, Path: "go.mod"},
		{FileID: 4, Path: "internal/app/app_test.go"},
		{FileID: 3, Path: "internal/app/files.go"},
		{FileID: 5, Path: "internal/app/sample.php"},
		{FileID: 6, Path: "internal/app/sample.py"},
		{FileID: 7, Path: "internal/app/sample.rs"},
		{FileID: 8, Path: "internal/app/sample.svelte"},
		{FileID: 9, Path: "internal/app/sample.ts"},
		{FileID: 10, Path: "vendor/lib.php"},
	}
	writeIndexEntries(t, root, files)
}

func writeIndexEntries(t *testing.T, root string, files []index.FileEntry) {
	t.Helper()
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		t.Fatalf("mkdir store: %v", err)
	}
	for i := range files {
		info, err := os.Stat(pathJoin(root, files[i].Path))
		if err != nil {
			t.Fatalf("stat %s: %v", files[i].Path, err)
		}
		files[i].Size = info.Size()
		files[i].MTime = info.ModTime().Unix()
	}
	meta := store.NewMeta(config.IndexVersion, len(files), 0, 0, 0, "")
	if err := store.SaveMeta(store.MetaPath(root), meta); err != nil {
		t.Fatalf("write meta: %v", err)
	}
	if err := index.Serialize(root, files, nil, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize index: %v", err)
	}
}

func expectedMapOutput() string {
	return "" +
		"-go.mod:3\n" +
		"-internal/app/app.go:9\n" +
		"3-5 type StatusResponse struct { Indexed bool }\n" +
		"7-9 func Run(args []string) int\n" +
		"-internal/app/app_test.go:7\n" +
		"5-7 func TestRun(t *testing.T)\n" +
		"-internal/app/files.go:5\n" +
		"3-5 func normalizeGlob(glob string) string\n" +
		"-internal/app/sample.php:10\n" +
		"2 namespace Sample;\n" +
		"4-7 class Foo\n" +
		"5-6 public function Bar($x)\n" +
		"9-10 function Top($a, $b)\n" +
		"-internal/app/sample.py:6\n" +
		"1-3 class Foo\n" +
		"2-3 def Bar(self, x)\n" +
		"5-6 def Top(a, b)\n" +
		"-internal/app/sample.rs:7\n" +
		"1-2 struct Foo\n" +
		"5-6 fn top(x: i32) -> i32\n" +
		"-internal/app/sample.svelte:13\n" +
		"SCRIPT\n" +
		"func\n" +
		"3-4 greet\n" +
		"HTML\n" +
		"7-8 div#hero.title click.greet\n" +
		"CSS\n" +
		"11 .title\n" +
		"-internal/app/sample.ts:36\n" +
		"import ./\n" +
		"1 editor_renderer EditorPosition,EditorSelection\n" +
		"func\n" +
		"3-8 export comparePosition a:EditorPosition b:EditorPosition\n" +
		"10-24 export normalizeSelection selection:EditorSelection\n" +
		"26-32 export lineUtf16Length text:string\n" +
		"34-36 export clampColUtf16 text:string col_utf16:number\n"
}

func expectedMapOutputCompact() string {
	return "" +
		"-go.mod:3\n" +
		"-internal/app/app.go:9\n" +
		"3-5 type StatusResponse struct Indexed bool\n" +
		"7-9 func Run args []string int\n" +
		"-internal/app/app_test.go:7\n" +
		"5-7 func TestRun t *testing.T\n" +
		"-internal/app/files.go:5\n" +
		"3-5 func normalizeGlob glob string string\n" +
		"-internal/app/sample.php:10\n" +
		"2 namespace Sample\n" +
		"4-7 class Foo\n" +
		"5-6 public function Bar $x\n" +
		"9-10 function Top $a $b\n" +
		"-internal/app/sample.py:6\n" +
		"1-3 class Foo\n" +
		"2-3 def Bar self x\n" +
		"5-6 def Top a b\n" +
		"-internal/app/sample.rs:7\n" +
		"1-2 struct Foo\n" +
		"5-6 fn top x: i32 -> i32\n" +
		"-internal/app/sample.svelte:13\n" +
		"SCRIPT\n" +
		"func\n" +
		"3-4 greet\n" +
		"HTML\n" +
		"7-8 div#hero.title click.greet\n" +
		"CSS\n" +
		"11 .title\n" +
		"-internal/app/sample.ts:36\n" +
		"import ./\n" +
		"1 editor_renderer EditorPosition EditorSelection\n" +
		"func\n" +
		"3-8 export comparePosition a:EditorPosition b:EditorPosition\n" +
		"10-24 export normalizeSelection selection:EditorSelection\n" +
		"26-32 export lineUtf16Length text:string\n" +
		"34-36 export clampColUtf16 text:string col_utf16:number\n"
}

func mapExpectedTokens(t *testing.T, root string, content string) int64 {
	t.Helper()
	_ = root
	total, err := computeMapTokens(content)
	if err != nil {
		t.Fatalf("compute tokens: %v", err)
	}
	return total
}

func expectedMapSnapshotOutputFrom(content string, tokens int64) string {
	header := ">map_hash=" + mapHash16(content)
	header += " tokens" + strconv.FormatInt(tokens, 10)
	return header + "\n" + content
}

func writeSnapshotRepo(t *testing.T, root string, lines []string) {
	t.Helper()
	content := strings.Join(lines, "\n") + "\n"
	writeMapFile(t, root, "internal/app/app.go", content)
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"go"}}); err != nil {
		t.Fatalf("write config: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "internal/app/app.go"},
	}
	writeIndexEntries(t, root, files)
}

func writeTSMapRepo(t *testing.T, root string, content string) {
	t.Helper()
	writeMapFile(t, root, "src/sample.ts", content)
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"ts_js"}}); err != nil {
		t.Fatalf("write config: %v", err)
	}
	files := []index.FileEntry{
		{FileID: 1, Path: "src/sample.ts"},
	}
	writeIndexEntries(t, root, files)
}

func snapshotInitialLines() []string {
	lines := make([]string, 20)
	lines[0] = "package app"
	lines[2] = "func A() {"
	lines[3] = "}"
	lines[5] = "func B() {"
	lines[6] = "}"
	lines[8] = "func D() {"
	lines[9] = "}"
	lines[11] = "func E() {"
	lines[12] = "}"
	lines[14] = "func F() {"
	lines[15] = "}"
	return lines
}

func snapshotUpdatedLines() []string {
	lines := make([]string, 20)
	lines[0] = "package app"
	lines[2] = "func A() {"
	lines[3] = "}"
	lines[5] = "func C() {"
	lines[6] = "}"
	lines[8] = "func D() {"
	lines[9] = "}"
	lines[11] = "func E() {"
	lines[12] = "}"
	lines[14] = "func F() {"
	lines[15] = "}"
	lines[17] = "func B() {"
	lines[18] = "}"
	return lines
}

func expectedSnapshotMapOutput() string {
	return "" +
		"-internal/app/app.go:16\n" +
		"3-4 func A()\n" +
		"6-7 func B()\n" +
		"9-10 func D()\n" +
		"12-13 func E()\n" +
		"15-16 func F()\n"
}
