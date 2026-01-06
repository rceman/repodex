package app

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/memkit/repodex/internal/hash"
)

func TestRunHash(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "sample.txt")
	content := []byte("alpha\nbeta\n")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	out, err := captureStdout(t, func() error {
		return runHash(root, "sample.txt")
	})
	if err != nil {
		t.Fatalf("runHash: %v", err)
	}

	want := fmt.Sprintf("%016x\n", hash.Sum64(content))
	if out != want {
		t.Fatalf("unexpected hash output: %q", out)
	}

	next := []byte("alpha\nbeta\ngamma\n")
	if err := os.WriteFile(path, next, 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	out2, err := captureStdout(t, func() error {
		return runHash(root, "sample.txt")
	})
	if err != nil {
		t.Fatalf("runHash: %v", err)
	}
	if out2 == out {
		t.Fatalf("expected hash to change after content update")
	}
}
