package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/memkit/repodex/internal/hash"
	"github.com/memkit/repodex/internal/store"
)

const (
	readGuardDefaultTimeoutSeconds = 120
	readGuardMaxTimeoutSeconds     = 3600
	readGuardMaxEntries            = 10_000
	readGuardMaxCaptureBytes       = 8 * 1024 * 1024
	readGuardCacheVersion          = 1
	readGuardCacheFile             = "read_guard_cache.json"
	readGuardSQLiteBucket          = "read_guard"
	readGuardSQLiteKey             = "cache_v1"
)

const readGuardDuplicateMessage = "you have seen this content already. use --reread if you forgot."

type readGuardEntry struct {
	CommandKey   string `json:"command_key"`
	ContentHash  string `json:"content_hash"`
	LastSeenUnix int64  `json:"last_seen_unix"`
}

type readGuardCache struct {
	Version int              `json:"version"`
	Entries []readGuardEntry `json:"entries"`
}

func stripRereadFlag(args []string) ([]string, bool) {
	if len(args) == 0 {
		return nil, false
	}
	out := make([]string, 0, len(args))
	reread := false
	for _, token := range args {
		if token == "--reread" {
			reread = true
			continue
		}
		out = append(out, token)
	}
	return out, reread
}

func normalizeCommandKey(args []string) string {
	if len(args) == 0 {
		return ""
	}
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		trimmed := strings.TrimSpace(arg)
		trimmed = strings.ReplaceAll(trimmed, "\\", "/")
		parts = append(parts, trimmed)
	}
	return strings.Join(parts, "|")
}

func readGuardTimeoutForRoot(root string) int {
	timeout := readGuardDefaultTimeoutSeconds
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return timeout
	}
	if cfg.ReadGuardTimeoutSeconds < 1 || cfg.ReadGuardTimeoutSeconds > readGuardMaxTimeoutSeconds {
		return timeout
	}
	return cfg.ReadGuardTimeoutSeconds
}

func runWithReadGuard(root string, args []string, reread bool, timeoutSeconds int, enabled bool, fn func() error) error {
	if !enabled || reread {
		return fn()
	}
	if timeoutSeconds < 1 {
		timeoutSeconds = readGuardDefaultTimeoutSeconds
	}
	data, err := captureStdoutBytes(fn)
	if err != nil {
		_ = writeCapturedOutput(data)
		return err
	}
	if len(data) > readGuardMaxCaptureBytes {
		return writeCapturedOutput(data)
	}

	commandKey := normalizeCommandKey(args)
	contentHash := fmt.Sprintf("%016x", hash.Sum64(data))
	nowUnix := time.Now().Unix()
	cache, _ := loadReadGuardCache(root)
	cache = pruneReadGuardCache(cache, nowUnix, timeoutSeconds)
	if isDuplicateRead(cache, commandKey, contentHash, nowUnix, timeoutSeconds) {
		_, writeErr := fmt.Fprintln(os.Stdout, readGuardDuplicateMessage)
		return writeErr
	}
	if err := writeCapturedOutput(data); err != nil {
		return err
	}
	cache = upsertReadGuardEntry(cache, commandKey, contentHash, nowUnix)
	cache = capReadGuardCache(cache, readGuardMaxEntries)
	_ = saveReadGuardCache(root, cache)
	return nil
}

func captureStdoutBytes(fn func() error) ([]byte, error) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	os.Stdout = w
	defer func() {
		os.Stdout = old
	}()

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
	data := <-readCh
	_ = r.Close()
	select {
	case readErr := <-readErrCh:
		return nil, readErr
	default:
	}
	if runErr != nil {
		return data, runErr
	}
	return data, nil
}

func writeCapturedOutput(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	_, err := os.Stdout.Write(data)
	return err
}

func readGuardCachePath(root string) string {
	return filepath.Join(store.Dir(root), readGuardCacheFile)
}

func loadReadGuardCache(root string) (readGuardCache, error) {
	dbPath := store.SQLitePath(root)
	if raw, ok, err := store.SQLiteGet(dbPath, readGuardSQLiteBucket, readGuardSQLiteKey); err == nil && ok {
		var cached readGuardCache
		if unmarshalErr := json.Unmarshal(raw, &cached); unmarshalErr == nil {
			_ = removeLegacyCacheFile(readGuardCachePath(root))
			if cached.Version == readGuardCacheVersion {
				return cached, nil
			}
			return readGuardCache{Version: readGuardCacheVersion, Entries: nil}, nil
		}
	}
	path := readGuardCachePath(root)
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return readGuardCache{Version: readGuardCacheVersion, Entries: nil}, nil
		}
		return readGuardCache{Version: readGuardCacheVersion, Entries: nil}, err
	}
	var cache readGuardCache
	if err := json.Unmarshal(raw, &cache); err != nil {
		return readGuardCache{Version: readGuardCacheVersion, Entries: nil}, err
	}
	if cache.Version != readGuardCacheVersion {
		return readGuardCache{Version: readGuardCacheVersion, Entries: nil}, nil
	}
	_ = store.SQLitePut(dbPath, readGuardSQLiteBucket, readGuardSQLiteKey, raw)
	_ = removeLegacyCacheFile(path)
	return cache, nil
}

func saveReadGuardCache(root string, cache readGuardCache) error {
	cache.Version = readGuardCacheVersion
	data, err := json.Marshal(cache)
	if err != nil {
		return err
	}
	return store.SQLitePut(store.SQLitePath(root), readGuardSQLiteBucket, readGuardSQLiteKey, data)
}

func removeLegacyCacheFile(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func pruneReadGuardCache(cache readGuardCache, nowUnix int64, timeoutSeconds int) readGuardCache {
	if timeoutSeconds < 1 {
		timeoutSeconds = readGuardDefaultTimeoutSeconds
	}
	cutoff := nowUnix - int64(timeoutSeconds*2)
	out := make([]readGuardEntry, 0, len(cache.Entries))
	for _, entry := range cache.Entries {
		if entry.LastSeenUnix < cutoff {
			continue
		}
		if entry.CommandKey == "" || entry.ContentHash == "" {
			continue
		}
		out = append(out, entry)
	}
	cache.Entries = out
	return cache
}

func isDuplicateRead(cache readGuardCache, commandKey string, contentHash string, nowUnix int64, timeoutSeconds int) bool {
	if commandKey == "" || contentHash == "" {
		return false
	}
	ttl := int64(timeoutSeconds)
	for _, entry := range cache.Entries {
		if entry.CommandKey != commandKey || entry.ContentHash != contentHash {
			continue
		}
		if nowUnix-entry.LastSeenUnix <= ttl {
			return true
		}
	}
	return false
}

func upsertReadGuardEntry(cache readGuardCache, commandKey string, contentHash string, nowUnix int64) readGuardCache {
	if commandKey == "" || contentHash == "" {
		return cache
	}
	for i := range cache.Entries {
		if cache.Entries[i].CommandKey == commandKey && cache.Entries[i].ContentHash == contentHash {
			cache.Entries[i].LastSeenUnix = nowUnix
			return cache
		}
	}
	cache.Entries = append(cache.Entries, readGuardEntry{
		CommandKey:   commandKey,
		ContentHash:  contentHash,
		LastSeenUnix: nowUnix,
	})
	return cache
}

func capReadGuardCache(cache readGuardCache, maxEntries int) readGuardCache {
	if maxEntries < 1 || len(cache.Entries) <= maxEntries {
		return cache
	}
	sort.Slice(cache.Entries, func(i, j int) bool {
		return cache.Entries[i].LastSeenUnix < cache.Entries[j].LastSeenUnix
	})
	cache.Entries = cache.Entries[len(cache.Entries)-maxEntries:]
	return cache
}

func shouldGuardAction(action string) bool {
	switch action {
	case "search", "files", "list", "map", "rules", "symbol":
		return true
	default:
		return false
	}
}
