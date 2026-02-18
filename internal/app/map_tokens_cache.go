package app

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/memkit/repodex/internal/store"
)

const mapTokensKey = "map"

const (
	mapTokensSQLiteBucket = "map_tokens"
	mapTokensSQLiteKey    = "cache_v1"
)

type mapTokensEntry struct {
	Hash   string
	Tokens int64
}

func loadMapTokensCache(root string) (map[string]mapTokensEntry, error) {
	if raw, ok, err := store.SQLiteGet(store.SQLitePath(root), mapTokensSQLiteBucket, mapTokensSQLiteKey); err == nil && ok {
		cached := make(map[string]mapTokensEntry)
		if unmarshalErr := json.Unmarshal(raw, &cached); unmarshalErr == nil {
			_ = removeLegacyCacheFile(mapTokensCachePath(root))
			return cached, nil
		}
	}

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
	if raw, marshalErr := json.Marshal(cache); marshalErr == nil {
		_ = store.SQLitePut(store.SQLitePath(root), mapTokensSQLiteBucket, mapTokensSQLiteKey, raw)
		_ = removeLegacyCacheFile(path)
	}
	return cache, nil
}

func writeMapTokensCache(root string, cache map[string]mapTokensEntry) error {
	raw, err := json.Marshal(cache)
	if err != nil {
		return err
	}
	return store.SQLitePut(store.SQLitePath(root), mapTokensSQLiteBucket, mapTokensSQLiteKey, raw)
}

func mapTokensCachePath(root string) string {
	return filepath.Join(store.Dir(root), "map_tokens_cache.dat")
}
