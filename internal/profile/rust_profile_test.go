package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRustProfileDetect(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name           string
		files          map[string]string
		want           bool
		reasonContains string
		matchCount     int
	}{
		{
			name: "cargo toml present",
			files: map[string]string{
				"Cargo.toml":  "name = \"demo\"",
				"src/main.rs": "fn main() {}",
			},
			want:           true,
			reasonContains: "Cargo.toml",
		},
		{
			name: "cargo toml without rs",
			files: map[string]string{
				"Cargo.toml": "name = \"demo\"",
			},
			want:           false,
			reasonContains: "",
		},
		{
			name: "cargo lock alone",
			files: map[string]string{
				"Cargo.lock": "version = 3",
				"src/lib.rs": "pub fn hello() {}",
			},
			want:           false,
			reasonContains: "",
		},
		{
			name: "rust toolchain present",
			files: map[string]string{
				"rust-toolchain": "stable",
				"src/lib.rs":     "pub fn hello() {}",
			},
			want:           true,
			reasonContains: "rust-toolchain",
		},
		{
			name: "count threshold reached",
			files: func() map[string]string {
				out := map[string]string{}
				for i := 0; i < 20; i++ {
					out[fmt.Sprintf("src/file%d.rs", i)] = "pub fn f() {}"
				}
				return out
			}(),
			want:           true,
			reasonContains: "20 .rs files",
		},
		{
			name: "count below threshold",
			files: map[string]string{
				"src/lib.rs": "pub fn hello() {}",
			},
			want:       false,
			matchCount: 1,
		},
		{
			name: "ignored dirs not counted",
			files: map[string]string{
				"target/skip.rs":          "fn main() {}",
				".cargo/registry/skip.rs": "fn main() {}",
				".cargo/git/skip.rs":      "fn main() {}",
				"src/real.rs":             "fn main() {}",
				"src/real2.rs":            "fn main() {}",
				"src/real3.rs":            "fn main() {}",
				"src/real4.rs":            "fn main() {}",
				"src/real5.rs":            "fn main() {}",
				"src/real6.rs":            "fn main() {}",
				"src/real7.rs":            "fn main() {}",
				"src/real8.rs":            "fn main() {}",
				"src/real9.rs":            "fn main() {}",
				"src/real10.rs":           "fn main() {}",
				"src/real11.rs":           "fn main() {}",
				"src/real12.rs":           "fn main() {}",
				"src/real13.rs":           "fn main() {}",
				"src/real14.rs":           "fn main() {}",
				"src/real15.rs":           "fn main() {}",
				"src/real16.rs":           "fn main() {}",
				"src/real17.rs":           "fn main() {}",
				"src/real18.rs":           "fn main() {}",
				"src/real19.rs":           "fn main() {}",
			},
			want:       false,
			matchCount: 19,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeRustProfileFiles(t, root, tc.files)
			outcome, err := newRustProfile().Detect(DetectContext{Root: root})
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

func writeRustProfileFiles(t *testing.T, root string, files map[string]string) {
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
