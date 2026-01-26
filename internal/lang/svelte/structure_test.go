package svelte

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSvelteStructureExtractorFixture(t *testing.T) {
	path := filepath.Join("testdata", "structure_fixture.svelte")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	entries, err := SvelteStructureExtractor{}.Structure(path, src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	expected := []struct {
		kind  string
		name  string
		start int
		end   int
		sig   string
		ret   string
	}{
		{"group", "SCRIPT", 0, 0, "SCRIPT", ""},
		{"prop", "projects", 2, 2, "prop projects:ProjectEntry[]", ""},
		{"prop", "draftName", 3, 3, "prop draftName", ""},
		{"prop", "panelMode", 4, 4, "prop panelMode:\"add\"|null", ""},
		{"func", "handleSelect", 5, 6, "func handleSelect(project:ProjectEntry):void", "void"},
		{"func", "submit", 7, 8, "func submit async (evt:SubmitEvent):Promise<void>", "Promise<void>"},
		{"func", "load", 12, 13, "func load async ()", ""},
		{"group", "HTML", 0, 0, "HTML", ""},
		{"each", "each", 16, 18, "each projects as project", ""},
		{"component", "FolderOpen", 17, 17, "component FolderOpen size.14", ""},
		{"if", "if", 20, 34, "if warning", ""},
		{"tag", "button", 21, 33, "button#panel.card.primary click.handleSelect keydown.handleTabKey", ""},
		{"tag", "input", 32, 32, "input.input input.handleInput click.handleSelect", ""},
		{"group", "CSS", 0, 0, "CSS", ""},
		{"css", ".card.primary", 37, 37, ".card.primary", ""},
		{"css", ".panel, .panel--active", 40, 40, ".panel, .panel--active", ""},
	}

	if len(entries) != len(expected) {
		t.Fatalf("unexpected entry count %d", len(entries))
	}
	for i, entry := range entries {
		want := expected[i]
		if entry.Kind != want.kind {
			t.Fatalf("entry %d kind mismatch: %s", i, entry.Kind)
		}
		if entry.Name != want.name {
			t.Fatalf("entry %d name mismatch: %s", i, entry.Name)
		}
		if entry.StartLine != want.start || entry.EndLine != want.end {
			t.Fatalf("entry %d range mismatch: %d-%d", i, entry.StartLine, entry.EndLine)
		}
		if entry.Signature != want.sig {
			t.Fatalf("entry %d signature mismatch: %s", i, entry.Signature)
		}
		if entry.ReturnType != want.ret {
			t.Fatalf("entry %d return type mismatch: %s", i, entry.ReturnType)
		}
	}
}

func TestSvelteStructureGroupsSkipEmpty(t *testing.T) {
	src := []byte("<div class=\"x\">\n</div>\n<style>\n  .x {\n  }\n</style>\n")
	entries, err := SvelteStructureExtractor{}.Structure("sample.svelte", src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	expected := []struct {
		kind string
		sig  string
	}{
		{"group", "HTML"},
		{"tag", "div.x"},
		{"group", "CSS"},
		{"css", ".x"},
	}
	if len(entries) != len(expected) {
		t.Fatalf("unexpected entry count %d", len(entries))
	}
	for i, entry := range entries {
		want := expected[i]
		if entry.Kind != want.kind {
			t.Fatalf("entry %d kind mismatch: %s", i, entry.Kind)
		}
		if entry.Signature != want.sig {
			t.Fatalf("entry %d signature mismatch: %s", i, entry.Signature)
		}
	}
}

func TestSvelteEventSeparatorAndQualifier(t *testing.T) {
	old := getOptions()
	t.Cleanup(func() {
		optionsMu.Lock()
		activeOptions = old
		optionsMu.Unlock()
	})

	Configure(Options{
		TagAttrFilter:       []string{"on:*"},
		ComponentAttrFilter: nil,
		ComponentExprPolicy: "literal_only",
		EventValueSeparator: "=",
		ShowEventValue:      true,
		HandlerQualifier:    "tail",
		ShowGroups:          false,
	})

	src := []byte("<div on:click={projectUiHandlers.handleSelect} onclick={handleClick}></div>\n")
	entries, err := SvelteStructureExtractor{}.Structure("sample.svelte", src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("unexpected entry count %d", len(entries))
	}
	if entries[0].Signature != "div click=handleSelect click=handleClick" {
		t.Fatalf("unexpected signature: %s", entries[0].Signature)
	}
}

func TestSvelteEventHideValue(t *testing.T) {
	old := getOptions()
	t.Cleanup(func() {
		optionsMu.Lock()
		activeOptions = old
		optionsMu.Unlock()
	})

	Configure(Options{
		TagAttrFilter:       []string{"on:*"},
		ComponentAttrFilter: nil,
		ComponentExprPolicy: "literal_only",
		EventValueSeparator: ".",
		ShowEventValue:      false,
		HandlerQualifier:    "full",
		ShowGroups:          false,
	})

	src := []byte("<div on:click={handleClick}></div>\n")
	entries, err := SvelteStructureExtractor{}.Structure("sample.svelte", src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("unexpected entry count %d", len(entries))
	}
	if entries[0].Signature != "div click" {
		t.Fatalf("unexpected signature: %s", entries[0].Signature)
	}
}
