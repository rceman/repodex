package app

import (
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

func TestStripRereadFlag(t *testing.T) {
	in := []string{"search", "foo", "--reread", "internal"}
	out, reread := stripRereadFlag(in)
	if !reread {
		t.Fatalf("expected reread=true")
	}
	if len(out) != 3 {
		t.Fatalf("unexpected args length: %d", len(out))
	}
	if out[0] != "search" || out[1] != "foo" || out[2] != "internal" {
		t.Fatalf("unexpected args: %#v", out)
	}
}

func TestIsDuplicateReadWindow(t *testing.T) {
	now := time.Now().Unix()
	cache := readGuardCache{
		Version: readGuardCacheVersion,
		Entries: []readGuardEntry{
			{CommandKey: "search|foo", ContentHash: "abc", LastSeenUnix: now - 30},
		},
	}
	if !isDuplicateRead(cache, "search|foo", "abc", now, 60) {
		t.Fatalf("expected duplicate in window")
	}
	if isDuplicateRead(cache, "search|foo", "abc", now, 10) {
		t.Fatalf("expected non-duplicate outside window")
	}
}

func TestRunWithReadGuardDuplicate(t *testing.T) {
	root := t.TempDir()
	args := []string{"search", "foo", "internal/app"}
	runFn := func() error {
		_, err := fmt.Fprintln(os.Stdout, "payload")
		return err
	}

	out1, err := captureReadGuardStdout(func() error {
		return runWithReadGuard(root, args, false, 60, true, runFn)
	})
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	if out1 != "payload\n" {
		t.Fatalf("unexpected first output: %q", out1)
	}

	// Regression guard for the cross-agent suppression defect: an independent
	// repeat must receive the full payload, never the elision notice. Agents
	// do not share context, so suppressing content corrupts their work.
	out2, err := captureReadGuardStdout(func() error {
		return runWithReadGuard(root, args, false, 60, true, runFn)
	})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if out2 != "payload\n" {
		t.Fatalf("independent repeat must return full content, got: %q", out2)
	}

	out3, err := captureReadGuardStdout(func() error {
		return runWithReadGuard(root, args, true, 60, true, runFn)
	})
	if err != nil {
		t.Fatalf("third run with reread: %v", err)
	}
	if out3 != "payload\n" {
		t.Fatalf("unexpected third output: %q", out3)
	}
}

func captureReadGuardStdout(fn func() error) (string, error) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w
	readCh := make(chan []byte, 1)
	readErrCh := make(chan error, 1)
	go func() {
		data, readErr := io.ReadAll(r)
		if readErr != nil {
			readErrCh <- readErr
			return
		}
		readCh <- data
	}()
	runErr := fn()
	_ = w.Close()
	os.Stdout = old
	data := <-readCh
	_ = r.Close()
	select {
	case readErr := <-readErrCh:
		return "", readErr
	default:
	}
	return string(data), runErr
}
