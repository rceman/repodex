package app

import (
	"encoding/binary"
	"io"
	"os"
	"path/filepath"

	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

const (
	tokensCacheMagic   = uint32(0x314e4b54) // "TKN1"
	tokensCacheVersion = uint32(1)
)

type tokenCacheEntry struct {
	Path    string
	Size    int64
	MTime   int64
	Hash64  uint64
	Tokens  int64
	Approx  bool
	Skipped bool
}

func loadTokensCache(root string) (map[string]tokenCacheEntry, bool, error) {
	path := tokensCachePath(root)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]tokenCacheEntry{}, false, nil
		}
		return nil, false, err
	}
	defer func() {
		_ = f.Close()
	}()

	var magic uint32
	if err := binary.Read(f, binary.LittleEndian, &magic); err != nil {
		return nil, false, err
	}
	if magic != tokensCacheMagic {
		return map[string]tokenCacheEntry{}, false, nil
	}
	var version uint32
	if err := binary.Read(f, binary.LittleEndian, &version); err != nil {
		return nil, false, err
	}
	if version != tokensCacheVersion {
		return map[string]tokenCacheEntry{}, false, nil
	}
	var count uint32
	if err := binary.Read(f, binary.LittleEndian, &count); err != nil {
		return nil, false, err
	}
	cache := make(map[string]tokenCacheEntry, count)
	for i := uint32(0); i < count; i++ {
		pathValue, err := readCacheString(f)
		if err != nil {
			return nil, false, err
		}
		var size int64
		if err := binary.Read(f, binary.LittleEndian, &size); err != nil {
			return nil, false, err
		}
		var mtime int64
		if err := binary.Read(f, binary.LittleEndian, &mtime); err != nil {
			return nil, false, err
		}
		var hash64 uint64
		if err := binary.Read(f, binary.LittleEndian, &hash64); err != nil {
			return nil, false, err
		}
		var tokens int64
		if err := binary.Read(f, binary.LittleEndian, &tokens); err != nil {
			return nil, false, err
		}
		var flags uint8
		if err := binary.Read(f, binary.LittleEndian, &flags); err != nil {
			return nil, false, err
		}
		cache[pathValue] = tokenCacheEntry{
			Path:    pathValue,
			Size:    size,
			MTime:   mtime,
			Hash64:  hash64,
			Tokens:  tokens,
			Approx:  flags&1 != 0,
			Skipped: flags&2 != 0,
		}
	}
	return cache, true, nil
}

func writeTokensCache(root string, entries []index.FileEntry, cache map[string]tokenCacheEntry) error {
	dir := store.Dir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ordered := make([]tokenCacheEntry, 0, len(entries))
	for _, entry := range entries {
		cached, ok := cache[entry.Path]
		if !ok {
			continue
		}
		ordered = append(ordered, cached)
	}
	if len(ordered) == 0 {
		if err := os.Remove(tokensCachePath(root)); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	tmp, err := os.CreateTemp(dir, "tokens_cache_*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}()
	if err := binary.Write(tmp, binary.LittleEndian, tokensCacheMagic); err != nil {
		return err
	}
	if err := binary.Write(tmp, binary.LittleEndian, tokensCacheVersion); err != nil {
		return err
	}
	if err := binary.Write(tmp, binary.LittleEndian, uint32(len(ordered))); err != nil {
		return err
	}
	for _, entry := range ordered {
		if err := writeCacheString(tmp, entry.Path); err != nil {
			return err
		}
		if err := binary.Write(tmp, binary.LittleEndian, entry.Size); err != nil {
			return err
		}
		if err := binary.Write(tmp, binary.LittleEndian, entry.MTime); err != nil {
			return err
		}
		if err := binary.Write(tmp, binary.LittleEndian, entry.Hash64); err != nil {
			return err
		}
		if err := binary.Write(tmp, binary.LittleEndian, entry.Tokens); err != nil {
			return err
		}
		var flags uint8
		if entry.Approx {
			flags |= 1
		}
		if entry.Skipped {
			flags |= 2
		}
		if err := binary.Write(tmp, binary.LittleEndian, flags); err != nil {
			return err
		}
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, tokensCachePath(root))
}

func cacheMatches(entry index.FileEntry, cached tokenCacheEntry) bool {
	return cached.Size == entry.Size && cached.MTime == entry.MTime && cached.Hash64 == entry.Hash64
}

func tokensCachePath(root string) string {
	return filepath.Join(store.Dir(root), "tokens_cache.dat")
}

func readCacheString(r io.Reader) (string, error) {
	var length uint32
	if err := binary.Read(r, binary.LittleEndian, &length); err != nil {
		return "", err
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

func writeCacheString(w io.Writer, value string) error {
	if err := binary.Write(w, binary.LittleEndian, uint32(len(value))); err != nil {
		return err
	}
	if _, err := io.WriteString(w, value); err != nil {
		return err
	}
	return nil
}
