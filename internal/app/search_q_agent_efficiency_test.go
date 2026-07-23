package app

import "testing"

func TestIndexableExtsForProfilesUnionsPolyglotExtensions(t *testing.T) {
	exts := indexableExtsForProfiles([]string{"go", "python", "typescript"})
	for _, ext := range []string{"go", "py", "pyi", "ts", "tsx"} {
		if _, ok := exts[ext]; !ok {
			t.Fatalf("expected extension %q in union: %#v", ext, exts)
		}
	}
}

func TestIsTestPathRecognizesSupportedLanguageConventions(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{path: "internal/app/search_q_test.go", want: true},
		{path: "tests/test_search.py", want: true},
		{path: "src/search_test.py", want: true},
		{path: "src/search.spec.ts", want: true},
		{path: "src/search.test.tsx", want: true},
		{path: "src/__tests__/search.ts", want: true},
		{path: "tests/search.rs", want: true},
		{path: "src/SearchTest.php", want: true},
		{path: "src/search.go", want: false},
		{path: "src/test_helpers.go", want: false},
		{path: "src/contest.py", want: false},
	}
	for _, tc := range tests {
		if got := isTestPath(tc.path); got != tc.want {
			t.Errorf("isTestPath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestEntryRankDemotesTestsAcrossProfiles(t *testing.T) {
	idxExts := map[string]struct{}{"py": {}, "ts": {}, "go": {}}
	if got := entryRank("src/service.py", idxExts); got != 1 {
		t.Fatalf("production rank = %d, want 1", got)
	}
	if got := entryRank("tests/test_service.py", idxExts); got != 2 {
		t.Fatalf("python test rank = %d, want 2", got)
	}
	if got := entryRank("src/service.spec.ts", idxExts); got != 2 {
		t.Fatalf("typescript test rank = %d, want 2", got)
	}
}
