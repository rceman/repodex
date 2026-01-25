package rust

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRustStructureExtractorFixture(t *testing.T) {
	path := filepath.Join("testdata", "structure_fixture.rs")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	entries, err := RustStructureExtractor{}.Structure(path, src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	expected := map[string]struct {
		kind  string
		start int
		end   int
		sig   string
		ret   string
	}{
		"Foo":            {"struct", 1, 2, "struct Foo", ""},
		"Kind":           {"enum", 5, 6, "enum Kind", ""},
		"Doer":           {"trait", 9, 10, "trait Doer", ""},
		"run":            {"func", 10, 10, "fn run(&self) -> i32", "i32"},
		"impl Foo":       {"impl", 13, 15, "impl Foo", ""},
		"bar":            {"method", 14, 15, "pub fn bar(&self) -> i32", "i32"},
		"top":            {"func", 19, 20, "fn top(x: i32) -> i32", "i32"},
		"inner":          {"mod", 23, 23, "mod inner", ""},
		"attrs":          {"func", 26, 27, "pub fn attrs() -> i32", "i32"},
		"wherey":         {"func", 30, 33, "fn wherey<T>(x: T) -> Result<T, Error> where T: Clone", "Result<T, Error>"},
		"comment_braces": {"func", 36, 38, "fn comment_braces()", ""},
		"somewhere":      {"func", 41, 42, "fn somewhere() -> SomewhereType", "SomewhereType"},
		"raw":            {"func", 45, 47, "fn raw() -> &'static str", "&'static str"},
	}
	if len(entries) != len(expected) {
		t.Fatalf("unexpected entry count %d", len(entries))
	}
	for _, entry := range entries {
		want, ok := expected[entry.Name]
		if !ok {
			t.Fatalf("unexpected entry %s", entry.Name)
		}
		if entry.Kind != want.kind {
			t.Fatalf("entry %s kind mismatch: %s", entry.Name, entry.Kind)
		}
		if entry.StartLine != want.start || entry.EndLine != want.end {
			t.Fatalf("entry %s range mismatch: %d-%d", entry.Name, entry.StartLine, entry.EndLine)
		}
		if entry.Signature != want.sig {
			t.Fatalf("entry %s signature mismatch: %s", entry.Name, entry.Signature)
		}
		if entry.ReturnType != want.ret {
			t.Fatalf("entry %s return type mismatch: %s", entry.Name, entry.ReturnType)
		}
		if strings.Contains(entry.Signature, "…") {
			t.Fatalf("entry %s signature contains truncation marker: %s", entry.Name, entry.Signature)
		}
	}
	for i := 1; i < len(entries); i++ {
		if entries[i].StartLine < entries[i-1].StartLine {
			t.Fatalf("entries are not ordered by start line")
		}
	}
}
