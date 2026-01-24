package python

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPythonStructureExtractorFixture(t *testing.T) {
	path := filepath.Join("testdata", "structure_fixture.py")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	entries, err := PythonStructureExtractor{}.Structure(path, src)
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
		"Foo":      {"class", 1, 7, "class Foo", ""},
		"__init__": {"method", 2, 3, "def __init__(self, x: int)", ""},
		"value":    {"method", 6, 7, "def value(self) -> int", "int"},
		"top":      {"func", 9, 10, "def top(a, b) -> int", "int"},
		"outer":    {"func", 12, 15, "def outer()", ""},
		"inner":    {"func", 13, 14, "def inner(y)", ""},
		"Baz":      {"class", 17, 18, "class Baz", ""},
		"Qux":      {"class", 20, 21, "class Qux", ""},
		"Bar":      {"class", 23, 25, "class Bar(Baz, Qux)", ""},
		"coro":     {"func", 27, 29, "async def coro(a, b)", ""},
		"stub":     {"func", 32, 32, "def stub(x: int) -> int", "int"},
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

func TestPythonStructureExtractorStubFixture(t *testing.T) {
	path := filepath.Join("testdata", "structure_fixture.pyi")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	entries, err := PythonStructureExtractor{}.Structure(path, src)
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
		"Stub":   {"class", 1, 2, "class Stub", ""},
		"method": {"method", 2, 2, "def method(self, x: int) -> str", "str"},
		"top":    {"func", 4, 4, "def top(x: int, y: int) -> int", "int"},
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
	}
}

func TestPythonStructureExtractorDedentComments(t *testing.T) {
	src := []byte(`class Foo:
    def bar(self):
        return 1
    # comment
    @decorator
def top():
    pass
`)
	entries, err := PythonStructureExtractor{}.Structure("fixture.py", src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	expected := map[string]struct {
		kind  string
		start int
		end   int
	}{
		"Foo": {"class", 1, 3},
		"bar": {"method", 2, 3},
		"top": {"func", 6, 7},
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
	}
}

func TestPythonStructureExtractorAllCommentsEOF(t *testing.T) {
	src := []byte(`# only comments
@decorator

`)
	entries, err := PythonStructureExtractor{}.Structure("fixture.py", src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("unexpected entry count %d", len(entries))
	}
}
