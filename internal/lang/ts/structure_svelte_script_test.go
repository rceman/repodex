package ts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTSStructureExtractorSvelteScriptFixture(t *testing.T) {
	path := filepath.Join("testdata", "svelte_script_ts_test.ts")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	entries, err := TSStructureExtractor{}.Structure("svelte_script.svelte.ts", src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	expected := []struct {
		kind  string
		start int
		end   int
		sig   string
	}{
		{"group", 0, 0, "import"},
		{"", 1, 1, "onMount"},
		{"group", 0, 0, "import $lib/editor"},
		{"", 2, 2, "editor_config APP_TITLE,EDITOR_PADDING"},
		{"", 3, 3, "editor_build_info formatAppTitleFromGlobal"},
		{"group", 0, 0, "import ../lib/editor"},
		{"", 4, 4, "editor_controller openFile,openFile openFileIpc"},
		{"group", 0, 0, "const"},
		{"", 6, 6, "appTitle returns formatAppTitleFromGlobal"},
		{"", 8, 8, "editorBundle returns createPageEditor"},
		{"group", 0, 0, "let"},
		{"", 7, 7, "editorScroll HTMLElement|null"},
		{"group", 0, 0, "react"},
		{"", 9, 9, "projectState $projectsStore.state"},
		{"group", 0, 0, "func"},
		{"", 10, 11, "setProjectPanelMode value:\"add\"|null"},
		{"", 12, 13, "setupPageLifecycle"},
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
