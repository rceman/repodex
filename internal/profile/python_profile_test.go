package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPythonProfileDetect(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name           string
		files          map[string]string
		want           bool
		reasonContains string
	}{
		{
			name: "pyproject present",
			files: map[string]string{
				"pyproject.toml": "[project]\nname = \"demo\"",
			},
			want:           true,
			reasonContains: "pyproject.toml",
		},
		{
			name: "requirements present",
			files: map[string]string{
				"requirements.txt": "requests==2.0.0",
			},
			want:           true,
			reasonContains: "requirements.txt",
		},
		{
			name: "setup.py present",
			files: map[string]string{
				"setup.py": "from setuptools import setup\nsetup()",
			},
			want:           true,
			reasonContains: "setup.py",
		},
		{
			name: "setup.cfg present",
			files: map[string]string{
				"setup.cfg": "[metadata]\nname=demo",
			},
			want:           true,
			reasonContains: "setup.cfg",
		},
		{
			name: "pipfile present",
			files: map[string]string{
				"Pipfile": "[packages]\nrequests = \"*\"",
			},
			want:           true,
			reasonContains: "Pipfile",
		},
		{
			name: "poetry.lock present",
			files: map[string]string{
				"poetry.lock": "[[package]]\nname = \"requests\"",
			},
			want:           true,
			reasonContains: "poetry.lock",
		},
		{
			name: "environment.yml present",
			files: map[string]string{
				"environment.yml": "name: demo",
			},
			want:           true,
			reasonContains: "environment.yml",
		},
		{
			name: "manifest depth2",
			files: map[string]string{
				"packages/app/pyproject.toml": "[project]\nname = \"demo\"",
			},
			want:           true,
			reasonContains: "pyproject.toml",
		},
		{
			name: "manifest too deep",
			files: map[string]string{
				"a/b/c/pyproject.toml": "[project]\nname = \"demo\"",
			},
			want: false,
		},
		{
			name: "threshold reached",
			files: map[string]string{
				"a.py": "",
				"b.py": "",
				"c.py": "",
				"d.py": "",
				"e.py": "",
			},
			want:           true,
			reasonContains: ".py files found",
		},
		{
			name: "threshold not reached",
			files: map[string]string{
				"a.py": "",
				"b.py": "",
				"c.py": "",
				"d.py": "",
			},
			want: false,
		},
		{
			name: "venv ignored for threshold",
			files: map[string]string{
				".venv/lib/site.py": "",
			},
			want: false,
		},
		{
			name: "__pycache__ ignored for threshold",
			files: map[string]string{
				"app/__pycache__/module.pyc": "",
			},
			want: false,
		},
		{
			name: "egg-info ignored for threshold",
			files: map[string]string{
				"pkg.egg-info/PKG-INFO":  "",
				"pkg.egg-info/module.py": "",
			},
			want: false,
		},
		{
			name: "ignored dirs do not trigger manifest",
			files: map[string]string{
				".venv/pyproject.toml":  "[project]\nname = \"demo\"",
				".git/requirements.txt": "requests==2.0.0",
			},
			want: false,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeProfileFiles(t, root, tc.files)
			profile := newPythonProfile()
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

func writeProfileFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for path, content := range files {
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
}
