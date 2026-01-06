package app

import (
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

func TestRunETagBasic(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	content := "first\nsecond\nthird\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	out, err := captureStdout(t, func() error {
		return runETag(root, path, 1, 2)
	})
	if err != nil {
		t.Fatalf("run etag: %v", err)
	}
	etag := strings.TrimSpace(out)
	if len(etag) != 16 {
		t.Fatalf("unexpected etag length %d", len(etag))
	}
	if _, err := hex.DecodeString(etag); err != nil {
		t.Fatalf("etag is not hex: %v", err)
	}
}

func TestRunETagDeterministic(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	content := "first\nsecond\nthird\n"
	if err := os.WriteFile(pathJoin(root, path), []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	out1, err := captureStdout(t, func() error {
		return runETag(root, path, 1, 3)
	})
	if err != nil {
		t.Fatalf("run etag: %v", err)
	}
	out2, err := captureStdout(t, func() error {
		return runETag(root, path, 1, 3)
	})
	if err != nil {
		t.Fatalf("run etag: %v", err)
	}
	if out1 != out2 {
		t.Fatalf("expected deterministic etag")
	}
}

func TestRunETagChangesWithContent(t *testing.T) {
	root := t.TempDir()
	path := "sample.txt"
	if err := os.WriteFile(pathJoin(root, path), []byte("alpha\nbeta\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	out1, err := captureStdout(t, func() error {
		return runETag(root, path, 1, 2)
	})
	if err != nil {
		t.Fatalf("run etag: %v", err)
	}
	if err := os.WriteFile(pathJoin(root, path), []byte("alpha\ngamma\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	out2, err := captureStdout(t, func() error {
		return runETag(root, path, 1, 2)
	})
	if err != nil {
		t.Fatalf("run etag: %v", err)
	}
	if out1 == out2 {
		t.Fatalf("expected etag to change")
	}
}

func TestRunETagErrors(t *testing.T) {
	root := t.TempDir()
	path := "missing.txt"
	if err := runETag(root, path, 1, 1); err == nil {
		t.Fatalf("expected missing file error")
	}
	validPath := "sample.txt"
	if err := os.WriteFile(pathJoin(root, validPath), []byte("alpha\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := runETag(root, validPath, 0, 1); err == nil {
		t.Fatalf("expected invalid range error")
	}
	if err := runETag(root, validPath, 2, 2); err == nil {
		t.Fatalf("expected out of bounds error")
	}
}
