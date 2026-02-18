package cachex

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/memkit/repodex/internal/store"
)

const CacheVersion = "v2"

const (
	sqliteCacheBucket = "file_cache"
)

// CacheEntry represents a serialized per-file cache record.
type CacheEntry struct {
	RelPath string       `json:"rel_path"`
	Size    int64        `json:"size"`
	MTime   int64        `json:"mtime"`
	Hash64  uint64       `json:"hash64"`
	Chunks  []LocalChunk `json:"chunks"`
	Tokens  [][]string   `json:"tokens"`
}

// LocalChunk mirrors a chunk without a global ChunkID.
type LocalChunk struct {
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Snippet string `json:"snippet"`
}

// CacheDir returns the cache directory for the current cache version under the repo root.
func CacheDir(root string) string {
	return filepath.Join(store.Dir(root), "cache", CacheVersion)
}

// Purge removes the cache directory for the current version entirely.
func Purge(root string) error {
	return os.RemoveAll(CacheDir(root))
}

// Save writes a cache entry for the provided file.
func Save(root string, entry CacheEntry) error {
	dir := CacheDir(root)
	entry.RelPath = filepath.ToSlash(entry.RelPath)
	path := cachePath(dir, entry.RelPath)
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	dbErr := store.SQLitePut(store.SQLitePath(root), sqliteCacheBucket, entry.RelPath, data)
	fileErr := writeFileAtomicReplace(path, data, 0o644)
	if fileErr != nil {
		return fileErr
	}
	_ = dbErr
	return nil
}

// LoadByPath reads a cache entry for the given relative path without stat validation.
func LoadByPath(root string, relPath string) (CacheEntry, bool, error) {
	normalized := filepath.ToSlash(relPath)
	if data, ok, err := store.SQLiteGet(store.SQLitePath(root), sqliteCacheBucket, normalized); err == nil && ok {
		entry, valid := decodeCacheEntry(data, normalized)
		if valid {
			return entry, true, nil
		}
	}
	path := cachePath(CacheDir(root), normalized)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return CacheEntry{}, false, nil
	}
	if err != nil {
		return CacheEntry{}, false, err
	}
	var entry CacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		_ = os.Remove(path)
		return CacheEntry{}, false, nil
	}
	if filepath.ToSlash(entry.RelPath) == normalized && len(entry.Chunks) == len(entry.Tokens) {
		_ = store.SQLitePut(store.SQLitePath(root), sqliteCacheBucket, normalized, data)
		return entry, true, nil
	}
	return CacheEntry{}, false, nil
}

func decodeCacheEntry(data []byte, normalized string) (CacheEntry, bool) {
	var entry CacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return CacheEntry{}, false
	}
	if filepath.ToSlash(entry.RelPath) != normalized {
		return CacheEntry{}, false
	}
	if len(entry.Chunks) != len(entry.Tokens) {
		return CacheEntry{}, false
	}
	return entry, true
}

func cachePath(dir string, relPath string) string {
	sum := sha1.Sum([]byte(filepath.ToSlash(relPath)))
	return filepath.Join(dir, hex.EncodeToString(sum[:])+".json")
}

func writeFileAtomicReplace(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmpFile, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := tmpFile.Name()
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	err = renameWithReplace(tmp, path)
	_ = os.Remove(tmp)
	return err
}

func renameWithReplace(tmp string, path string) error {
	var lastErr error
	for attempt := 0; attempt < 6; attempt++ {
		if err := os.Rename(tmp, path); err == nil {
			return nil
		} else {
			lastErr = err
		}
		if _, statErr := os.Stat(path); statErr == nil {
			if removeErr := os.Remove(path); removeErr == nil {
				if err := os.Rename(tmp, path); err == nil {
					return nil
				} else {
					lastErr = err
				}
			} else {
				lastErr = removeErr
			}
		}
		time.Sleep(time.Duration(attempt+1) * 2 * time.Millisecond)
	}
	// Cache writes are best-effort under concurrent writers.
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return lastErr
}
