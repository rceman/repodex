package search

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestGoAstFilters(t *testing.T) {
	root := t.TempDir()
	src := strings.Join([]string{
		"package main",
		"",
		"func Parse() {}",
		"",
		"func parse() {}",
		"",
		"func BigParse() {",
		"\tParse()",
		"\tparse()",
		"}",
	}, "\n")
	path := filepath.Join(root, "sample.go")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatalf("write file failed: %v", err)
	}

	results := makeResults("sample.go", 3, 5, 7, 8, 9)

	got := applyGoFilters(root, results, "parse", Options{FilterKind: "dec", WordsOnly: true})
	if !reflect.DeepEqual(resultLines(got), []uint32{3, 5}) {
		t.Fatalf("unexpected decl matches: %v", resultLines(got))
	}

	got = applyGoFilters(root, results, "Parse", Options{FilterKind: "dec", WordsOnly: true, MatchCase: true})
	if !reflect.DeepEqual(resultLines(got), []uint32{3}) {
		t.Fatalf("unexpected case-sensitive decl matches: %v", resultLines(got))
	}

	got = applyGoFilters(root, results, "parse", Options{FilterKind: "use", WordsOnly: true})
	if !reflect.DeepEqual(resultLines(got), []uint32{8, 9}) {
		t.Fatalf("unexpected use matches: %v", resultLines(got))
	}

	got = applyGoFilters(root, results, "Parse", Options{FilterKind: "use", WordsOnly: true, MatchCase: true})
	if !reflect.DeepEqual(resultLines(got), []uint32{8}) {
		t.Fatalf("unexpected case-sensitive use matches: %v", resultLines(got))
	}
}

func TestCandidatePoolSize(t *testing.T) {
	cases := []struct {
		topK int
		want int
	}{
		{topK: 1, want: 50},
		{topK: 5, want: 50},
		{topK: 6, want: 60},
		{topK: 10, want: 100},
	}
	for _, tc := range cases {
		if got := candidatePoolSize(tc.topK); got != tc.want {
			t.Fatalf("candidatePoolSize(%d) = %d, want %d", tc.topK, got, tc.want)
		}
	}
}

func makeResults(path string, lines ...uint32) []Result {
	results := make([]Result, 0, len(lines))
	for _, line := range lines {
		results = append(results, Result{Path: path, StartLine: line})
	}
	return results
}

func resultLines(results []Result) []uint32 {
	lines := make([]uint32, 0, len(results))
	for _, r := range results {
		lines = append(lines, r.StartLine)
	}
	return lines
}
