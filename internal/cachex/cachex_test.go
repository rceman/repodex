package cachex

import (
	"os"
	"sync"
	"testing"
)

func TestSaveConcurrentNoTempCollision(t *testing.T) {
	root := t.TempDir()
	entry := CacheEntry{
		RelPath: "internal/app/app.go",
		Size:    123,
		MTime:   456,
		Hash64:  789,
		Chunks: []LocalChunk{
			{Start: 1, End: 2, Snippet: "x"},
		},
		Tokens: [][]string{
			{"x"},
		},
	}

	const workers = 24
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Save(root, entry); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("save failed: %v", err)
	}

	loaded, ok, err := LoadByPath(root, entry.RelPath)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	if !ok {
		t.Fatalf("expected cache entry")
	}
	if loaded.RelPath != entry.RelPath {
		t.Fatalf("unexpected rel path: %q", loaded.RelPath)
	}
}

func TestLoadByPathCorruptJSONIsIgnored(t *testing.T) {
	root := t.TempDir()
	rel := "internal/app/app.go"
	dir := CacheDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := cachePath(dir, rel)
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatalf("write corrupt cache: %v", err)
	}
	entry, ok, err := LoadByPath(root, rel)
	if err != nil {
		t.Fatalf("load should not fail on corrupt json: %v", err)
	}
	if ok {
		t.Fatalf("expected cache miss for corrupt json, got %#v", entry)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("expected corrupt cache file removal, stat err=%v", statErr)
	}
}
