package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestEnsureGolangCILintUsesPrepopulatedLocalBinary(t *testing.T) {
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

	content := []byte("#!/bin/sh\nexit 0\n")
	mode := os.FileMode(0o755)
	if runtime.GOOS == "windows" {
		content = []byte("dummy")
		mode = 0o644
	}
	if err := os.WriteFile(binPath, content, mode); err != nil {
		t.Fatalf("write prepopulated binary: %v", err)
	}

	got, err := ensureGolangCILint(root)
	if err != nil {
		t.Fatalf("ensureGolangCILint error: %v", err)
	}
	if got != binPath {
		t.Fatalf("path=%q, want %q", got, binPath)
	}
}
