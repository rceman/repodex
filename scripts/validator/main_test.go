package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolveLintBinaryPrefersProjectLocalBinary(t *testing.T) {
	root := t.TempDir()
	binDir := filepath.Join(root, ".repodex", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatalf("mkdir bin dir: %v", err)
	}
	binName := "golangci-lint"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(binDir, binName)
	if err := os.WriteFile(binPath, []byte("dummy"), 0o755); err != nil {
		t.Fatalf("write binary: %v", err)
	}

	got, err := resolveLintBinary(root)
	if err != nil {
		t.Fatalf("resolveLintBinary error: %v", err)
	}
	if got != binPath {
		t.Fatalf("path=%q, want %q", got, binPath)
	}
}

func TestImpactedPackagesUsesLocalPatterns(t *testing.T) {
	pkgs := impactedPackages([]string{
		"internal/app/app.go",
		"internal/mem/db.go",
		"go.mod",
	})
	want := map[string]bool{
		"./internal/app": true,
		"./internal/mem": true,
		"./...":          true,
	}
	if len(pkgs) != len(want) {
		t.Fatalf("pkgs=%v", pkgs)
	}
	for _, p := range pkgs {
		if !want[p] {
			t.Fatalf("unexpected package pattern %q", p)
		}
	}
}
