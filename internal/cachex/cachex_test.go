package cachex

import (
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
