package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSvelteProfileDetect(t *testing.T) {
	cases := []struct {
		name           string
		files          map[string]string
		expectMatch    bool
		expectContains []string
		expectCount    int
	}{
		{
			name: "package.json svelte dep",
			files: map[string]string{
				"package.json":   `{"dependencies":{"svelte":"^4.0.0"}}`,
				"src/App.svelte": "<script>\n</script>\n",
			},
			expectMatch:    true,
			expectContains: []string{"package.json present", ".svelte files counted"},
			expectCount:    1,
		},
		{
			name: "svelte config present",
			files: map[string]string{
				"svelte.config.js": "export default {}",
				"src/App.svelte":   "<script>\n</script>\n",
			},
			expectMatch:    true,
			expectContains: []string{"svelte.config.js present"},
			expectCount:    1,
		},
		{
			name:        "no manifest threshold met",
			files:       makeSvelteFiles("src", 10),
			expectMatch: true,
			expectContains: []string{
				".svelte files found (>= 10 threshold)",
			},
			expectCount: 10,
		},
		{
			name: "manifest but no svelte files",
			files: map[string]string{
				"svelte.config.js":            "export default {}",
				"node_modules/foo/App.svelte": "<script>\n</script>\n",
			},
			expectMatch: false,
			expectCount: 0,
		},
		{
			name: "weak manifest in subdir",
			files: map[string]string{
				"apps/site/vite.config.ts": `import { svelte } from "@sveltejs/vite-plugin-svelte";`,
				"apps/site/App.svelte":     "<script>\n</script>\n",
			},
			expectMatch:    true,
			expectContains: []string{"vite.config.ts present"},
			expectCount:    1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeSvelteFiles(t, root, tc.files)

			outcome, err := newSvelteProfile().Detect(DetectContext{Root: root})
			if err != nil {
				t.Fatalf("detect: %v", err)
			}
			if outcome.Matched != tc.expectMatch {
				t.Fatalf("matched %v, want %v", outcome.Matched, tc.expectMatch)
			}
			if tc.expectCount != 0 && outcome.MatchCount != tc.expectCount {
				t.Fatalf("match count %d, want %d", outcome.MatchCount, tc.expectCount)
			}
			for _, fragment := range tc.expectContains {
				if !strings.Contains(outcome.Reason, fragment) {
					t.Fatalf("expected reason to contain %q, got %q", fragment, outcome.Reason)
				}
			}
		})
	}
}

func makeSvelteFiles(prefix string, count int) map[string]string {
	files := make(map[string]string, count)
	for i := 0; i < count; i++ {
		path := filepath.Join(prefix, fmt.Sprintf("Component%d.svelte", i))
		files[path] = "<script>\n</script>\n"
	}
	return files
}

func writeSvelteFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for path, content := range files {
		fullPath := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			t.Fatalf("write file: %v", err)
		}
	}
}
