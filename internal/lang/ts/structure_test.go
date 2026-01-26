package ts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTSStructureExtractorFixture(t *testing.T) {
	path := filepath.Join("testdata", "structure_fixture.ts")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	entries, err := TSStructureExtractor{}.Structure(path, src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	expected := []struct {
		kind  string
		start int
		end   int
		sig   string
	}{
		{"group", 0, 0, "import ./"},
		{"", 1, 1, "editor_renderer EditorPosition,EditorSelection"},
		{"group", 0, 0, "func"},
		{"", 3, 8, "export comparePosition a:EditorPosition b:EditorPosition"},
		{"", 10, 24, "export normalizeSelection selection:EditorSelection"},
		{"", 26, 32, "export lineUtf16Length text:string"},
		{"", 34, 36, "export clampColUtf16 text:string col_utf16:number"},
	}

	if len(entries) != len(expected) {
		t.Fatalf("unexpected entry count %d", len(entries))
	}
	for i, entry := range entries {
		want := expected[i]
		if entry.Kind != want.kind {
			t.Fatalf("entry %d kind mismatch: %s", i, entry.Kind)
		}
		if entry.StartLine != want.start || entry.EndLine != want.end {
			t.Fatalf("entry %d range mismatch: %d-%d", i, entry.StartLine, entry.EndLine)
		}
		if entry.Signature != want.sig {
			t.Fatalf("entry %d signature mismatch: %s", i, entry.Signature)
		}
	}
}

func TestTSStructureExtractorImportMerges(t *testing.T) {
	path := filepath.Join("testdata", "imports_fixture.ts")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	entries, err := TSStructureExtractor{}.Structure(path, src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	expected := []struct {
		kind  string
		start int
		end   int
		sig   string
	}{
		{"group", 0, 0, "import $lib/components"},
		{"", 1, 1, "EditorPane"},
		{"", 2, 2, "Footer"},
		{"group", 0, 0, "import $lib/ipc"},
		{"", 3, 4, "editor_ipc docWatchStart,docWatchStop"},
	}

	if len(entries) != len(expected) {
		t.Fatalf("unexpected entry count %d", len(entries))
	}
	for i, entry := range entries {
		want := expected[i]
		if entry.Kind != want.kind {
			t.Fatalf("entry %d kind mismatch: %s", i, entry.Kind)
		}
		if entry.StartLine != want.start || entry.EndLine != want.end {
			t.Fatalf("entry %d range mismatch: %d-%d", i, entry.StartLine, entry.EndLine)
		}
		if entry.Signature != want.sig {
			t.Fatalf("entry %d signature mismatch: %s", i, entry.Signature)
		}
	}
}
