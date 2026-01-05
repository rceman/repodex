package format

import (
	"bytes"
	"testing"

	"github.com/memkit/repodex/internal/search"
)

func TestWriteSearchCompactOutput(t *testing.T) {
	results := []search.Result{
		{
			Path:      "b.go",
			StartLine: 120,
			Snippet:   "  func runSearch() error {\n  return nil\n}",
			Why:       []string{"run", "search"},
		},
		{
			Path:      "b.go",
			StartLine: 5,
			MatchLine: 7,
			Snippet:   "  -dash\nnext",
		},
		{
			Path:      "a.go",
			StartLine: 42,
			Snippet:   "   alpha",
		},
	}

	var buf bytes.Buffer
	if err := WriteSearchCompact(&buf, results, SearchOptions{}); err != nil {
		t.Fatalf("format error: %v", err)
	}

	want := "" +
		"-a.go\n" +
		"42: alpha\n" +
		"-b.go\n" +
		"7: -dash\n" +
		"120: func runSearch() error {\n"

	got := buf.String()
	if got != want {
		t.Fatalf("unexpected output:\n%s", got)
	}
}

func TestWriteSearchCompactExpandsMatchLines(t *testing.T) {
	results := []search.Result{
		{
			Path:       "file.go",
			MatchLines: []uint32{10, 15},
			MatchTexts: []string{"  func run() {}", "  run()"},
		},
	}

	var buf bytes.Buffer
	if err := WriteSearchCompact(&buf, results, SearchOptions{}); err != nil {
		t.Fatalf("format error: %v", err)
	}

	want := "" +
		"-file.go\n" +
		"10: func run() {}\n" +
		"15: run()\n"

	got := buf.String()
	if got != want {
		t.Fatalf("unexpected output:\n%s", got)
	}
}
