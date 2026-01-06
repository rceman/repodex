package php

import (
	"strings"
	"testing"
)

func TestPHPStructureExtractorBasic(t *testing.T) {
	src := []byte(`<?php
namespace Sample;

class Foo {
	public function Bar($x) {
	}
}

function Top($a, $b) {
}
`)
	entries, err := PHPStructureExtractor{}.Structure("fixture.php", src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	expected := map[string]struct {
		kind  string
		start int
		end   int
		sig   string
	}{
		"Sample": {"namespace", 2, 2, "namespace Sample;"},
		"Foo":    {"class", 4, 7, "class Foo"},
		"Bar":    {"method", 5, 6, "public function Bar($x)"},
		"Top":    {"func", 9, 10, "function Top($a, $b)"},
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

func TestPHPStructureExtractorCommentsAndBraces(t *testing.T) {
	src := []byte(`<?php
class Outer {
	// function Ignored() {}
	public function A() {
		if ($x) { $y = 1; }
	}
}
/* block
function Skip() {}
*/
function B() {}
`)
	entries, err := PHPStructureExtractor{}.Structure("fixture.php", src)
	if err != nil {
		t.Fatalf("extract structure: %v", err)
	}
	expected := map[string]struct {
		kind  string
		start int
		end   int
		sig   string
	}{
		"Outer": {"class", 2, 7, "class Outer"},
		"A":     {"method", 4, 6, "public function A()"},
		"B":     {"func", 11, 11, "function B()"},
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
	}
}
