package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMetaCorruptJSONReturnsNotExist(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".repodex", "meta.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatalf("write corrupt meta: %v", err)
	}
	_, err := LoadMeta(path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("expected corrupt meta removal, stat err=%v", statErr)
	}
}

func TestSaveMetaAtomicRoundTrip(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".repodex", "meta.json")
	in := NewMeta(1, 2, 3, 4, 5, "head")
	if err := SaveMeta(path, in); err != nil {
		t.Fatalf("save meta: %v", err)
	}
	out, err := LoadMeta(path)
	if err != nil {
		t.Fatalf("load meta: %v", err)
	}
	if out.IndexVersion != in.IndexVersion || out.FileCount != in.FileCount {
		t.Fatalf("unexpected meta round-trip: %#v", out)
	}
}
