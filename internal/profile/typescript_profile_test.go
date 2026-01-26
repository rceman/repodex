package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypeScriptProfileDetect(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name           string
		files          map[string]string
		want           bool
		reasonContains string
		matchCount     int
	}{
		{
			name: "tsconfig present",
			files: map[string]string{
				"tsconfig.json": "{}", "src/main.ts": "export const x = 1",
			},
			want:           true,
			reasonContains: "tsconfig.json",
		},
		{
			name: "tsconfig base nested",
			files: map[string]string{
				"configs/tsconfig.base.json": "{}",
				"src/main.ts":                "export const x = 1",
			},
			want:           true,
			reasonContains: "tsconfig.base.json",
		},
		{
			name: "count threshold reached",
			files: func() map[string]string {
				out := map[string]string{}
				for i := 0; i < typescriptCountThresh; i++ {
					out[fmt.Sprintf("src/file%d.ts", i)] = "export const x = 1"
				}
				return out
			}(),
			want:           true,
			reasonContains: fmt.Sprintf("%d .ts files counted", typescriptCountThresh),
		},
		{
			name: "count below threshold",
			files: map[string]string{
				"src/main.ts": "export const x = 1",
			},
			want:       false,
			matchCount: 1,
		},
		{
			name: "ignored dirs not counted",
			files: map[string]string{
				"node_modules/skip.ts": "export const skip = true",
				"src/real1.ts":         "export const x = 1",
				"src/real2.ts":         "export const x = 1",
				"src/real3.ts":         "export const x = 1",
				"src/real4.ts":         "export const x = 1",
			},
			want:       false,
			matchCount: 4,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTypeScriptProfileFiles(t, root, tc.files)
			outcome, err := newTypeScriptProfile().Detect(DetectContext{Root: root})
			if err != nil {
				t.Fatalf("detect: %v", err)
			}
			if outcome.Matched != tc.want {
				t.Fatalf("matched=%v want %v (reason=%q)", outcome.Matched, tc.want, outcome.Reason)
			}
			if tc.reasonContains != "" && !strings.Contains(outcome.Reason, tc.reasonContains) {
				t.Fatalf("expected reason to contain %q, got %q", tc.reasonContains, outcome.Reason)
			}
			if tc.matchCount > 0 && outcome.MatchCount != tc.matchCount {
				t.Fatalf("expected match count %d, got %d", tc.matchCount, outcome.MatchCount)
			}
		})
	}
}

func writeTypeScriptProfileFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
}
