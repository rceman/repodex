package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPHPProfileDetect(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name           string
		files          map[string]string
		want           bool
		reasonContains string
	}{
		{
			name: "composer root require php",
			files: map[string]string{
				"composer.json": `{"require":{"php":"^8.2"}}`,
			},
			want:           true,
			reasonContains: "composer.json requires php",
		},
		{
			name: "composer root no require php with php file",
			files: map[string]string{
				"composer.json": `{"require":{"symfony/console":"^7.0"}}`,
				"src/App.php":   "<?php echo 'hi';",
			},
			want:           true,
			reasonContains: "php file within depth 6",
		},
		{
			name: "composer root no require php no php files",
			files: map[string]string{
				"composer.json": `{"require":{"symfony/console":"^7.0"}}`,
			},
			want: false,
		},
		{
			name: "composer depth2 require php",
			files: map[string]string{
				"packages/app/composer.json": `{"require":{"php":">=8.1"}}`,
			},
			want:           true,
			reasonContains: "composer.json requires php",
		},
		{
			name: "composer deeper than depth2 ignored",
			files: map[string]string{
				"a/b/c/composer.json": `{"require":{"php":">=8.1"}}`,
			},
			want: false,
		},
		{
			name: "invalid composer with php file",
			files: map[string]string{
				"composer.json": "{",
				"index.php":     "<?php echo 'hi';",
			},
			want: true,
		},
		{
			name: "threshold reached without composer",
			files: map[string]string{
				"a.php": "",
				"b.php": "",
				"c.php": "",
				"d.php": "",
				"e.php": "",
			},
			want:           true,
			reasonContains: ".php files found",
		},
		{
			name: "threshold not reached without composer",
			files: map[string]string{
				"a.php": "",
				"b.php": "",
				"c.php": "",
				"d.php": "",
			},
			want: false,
		},
		{
			name: "vendor php ignored for threshold",
			files: map[string]string{
				"vendor/foo/bar.php": "",
			},
			want: false,
		},
		{
			name: "vendor composer ignored for discovery",
			files: map[string]string{
				"vendor/composer.json": `{"require":{"php":"^8.2"}}`,
			},
			want: false,
		},
		{
			name: "git and repodex ignored",
			files: map[string]string{
				".git/composer.json":     `{"require":{"php":"^8.2"}}`,
				".repodex/ignored.php":   "<?php",
				"vendor/ignored.php":     "<?php",
				"vendor/composer.json":   `{"require":{"php":"^8.2"}}`,
				".repodex/composer.json": `{"require":{"php":"^8.2"}}`,
			},
			want: false,
		},
		{
			name: "multiple composer any hit wins",
			files: map[string]string{
				"composer.json":              `{"require":{"symfony/console":"^7.0"}}`,
				"packages/app/composer.json": `{"require":{"php":">=8.1"}}`,
			},
			want: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFiles(t, root, tc.files)
			profile := newPHPProfile()
			got, err := profile.Detect(DetectContext{Root: root})
			if err != nil {
				t.Fatalf("detect error: %v", err)
			}
			if got.Matched != tc.want {
				t.Fatalf("expected matched %v, got %v", tc.want, got.Matched)
			}
			if tc.want && got.Reason == "" {
				t.Fatalf("expected reason when matched")
			}
			if tc.want && tc.reasonContains != "" && !strings.Contains(got.Reason, tc.reasonContains) {
				t.Fatalf("expected reason %q, got %q", tc.reasonContains, got.Reason)
			}
		})
	}
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
}
