package app

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/memkit/repodex/internal/store"
)

const mapTokensKey = "map"

type mapTokensEntry struct {
	Hash   string
	Tokens int64
}

func loadMapTokensCache(root string) (map[string]mapTokensEntry, error) {
	path := mapTokensCachePath(root)
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]mapTokensEntry{}, nil
		}
		return nil, err
	}
	defer func() {
		_ = file.Close()
	}()

	cache := make(map[string]mapTokensEntry)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) != 3 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		hash := strings.TrimSpace(parts[1])
		if key == "" || hash == "" {
			continue
		}
		value, err := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
		if err != nil {
			continue
		}
		cache[key] = mapTokensEntry{
			Hash:   hash,
			Tokens: value,
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return cache, nil
}

func writeMapTokensCache(root string, cache map[string]mapTokensEntry) error {
	dir := store.Dir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "map_tokens_cache_*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}()

	keys := make([]string, 0, len(cache))
	for key := range cache {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		entry := cache[key]
		if _, err := fmt.Fprintf(tmp, "%s:%s:%d\n", key, entry.Hash, entry.Tokens); err != nil {
			return err
		}
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, mapTokensCachePath(root))
}

func mapTokensCachePath(root string) string {
	return filepath.Join(store.Dir(root), "map_tokens_cache.dat")
}
