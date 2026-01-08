package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoDetectEarlyStop(t *testing.T) {
	root := t.TempDir()
	match := filepath.Join(root, "pkg", "main.go")
	if err := os.MkdirAll(filepath.Dir(match), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(match, []byte("package main\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatalf("write match: %v", err)
	}

	poisonDir := filepath.Join(root, "z", "poison")
	if err := os.MkdirAll(filepath.Dir(poisonDir), 0o755); err != nil {
		t.Fatalf("mkdir poison parent: %v", err)
	}
	if err := os.Mkdir(poisonDir, 0o000); err != nil {
		t.Fatalf("mkdir poison: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(poisonDir, 0o755)
	})

	profile := goProfile{}
	ctx := DetectContext{Root: root}
	outcome, err := profile.Detect(ctx)
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	if !outcome.Matched {
		t.Fatalf("expected go profile to be detected")
	}
	if outcome.Reason == "" {
		t.Fatalf("expected reason for go detection")
	}
	if !strings.Contains(outcome.Reason, ".go files") {
		t.Fatalf("unexpected reason: %s", outcome.Reason)
	}
}
