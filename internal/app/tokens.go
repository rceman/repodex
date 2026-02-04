package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
	"unsafe"

	tiktoken "github.com/pkoukk/tiktoken-go"

	"github.com/memkit/repodex/internal/fetch"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/store"
)

const (
	tokenEncoding       = "o200k_base"
	smallTokenFileBytes = 256
)

type tokenEntry struct {
	path   string
	tokens int
	approx bool
}

func runTokens(root string, target string, timing bool) error {
	if err := runIndexSync(root); err != nil {
		return err
	}
	start := time.Time{}
	if timing {
		start = time.Now()
	}
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	entries, err := index.LoadFileEntries(store.FilesPath(root))
	if err != nil {
		return err
	}
	prefix, file, err := resolveTokensTarget(rootReal, target)
	if err != nil {
		return err
	}
	indexed := make(map[string]index.FileEntry, len(entries))
	for _, entry := range entries {
		indexed[entry.Path] = entry
	}
	cache, cacheOK, err := loadTokensCache(root)
	if err != nil {
		return err
	}
	cacheDirty := false

	var tke *tiktoken.Tiktoken
	var tkeErr error
	getTokenizer := func() (*tiktoken.Tiktoken, error) {
		if tke != nil || tkeErr != nil {
			return tke, tkeErr
		}
		tke, tkeErr = tiktoken.GetEncoding(tokenEncoding)
		return tke, tkeErr
	}

	printTiming := func() error {
		if !timing {
			return nil
		}
		_, err := fmt.Fprintf(os.Stdout, "> exec time : %.3fs\n", time.Since(start).Seconds())
		return err
	}
	writeCache := func() error {
		if !cacheDirty && cacheOK {
			return nil
		}
		return writeTokensCache(root, entries, cache)
	}

	if file != "" {
		entry, ok := indexed[file]
		if !ok {
			count, approx, skipped, err := tokenCountForPath(rootReal, file, getTokenizer, false)
			if err != nil {
				return err
			}
			if skipped {
				return fmt.Errorf("file not eligible for token count: %s", file)
			}
			if approx {
				if _, err = fmt.Fprintf(os.Stdout, "~%d\n", count); err != nil {
					return err
				}
				return printTiming()
			}
			if _, err = fmt.Fprintln(os.Stdout, count); err != nil {
				return err
			}
			return printTiming()
		}
		count, approx, skipped, updated, err := tokenCountForEntry(rootReal, entry, getTokenizer, false, cache)
		if err != nil {
			return err
		}
		if skipped {
			return fmt.Errorf("file not eligible for token count: %s", file)
		}
		if updated {
			cacheDirty = true
		}
		if approx {
			if _, err = fmt.Fprintf(os.Stdout, "~%d\n", count); err != nil {
				return err
			}
			if err := writeCache(); err != nil {
				return err
			}
			return printTiming()
		}
		if _, err = fmt.Fprintln(os.Stdout, count); err != nil {
			return err
		}
		if err := writeCache(); err != nil {
			return err
		}
		return printTiming()
	}

	list := make([]tokenEntry, 0, len(entries))
	for _, entry := range entries {
		if prefix != "" && !tokensPathMatchesPrefix(entry.Path, prefix) {
			continue
		}
		count, approx, skipped, updated, err := tokenCountForEntry(rootReal, entry, getTokenizer, true, cache)
		if err != nil {
			return err
		}
		if skipped {
			continue
		}
		if updated {
			cacheDirty = true
		}
		list = append(list, tokenEntry{path: entry.Path, tokens: count, approx: approx})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].tokens != list[j].tokens {
			return list[i].tokens > list[j].tokens
		}
		return list[i].path < list[j].path
	})
	for _, item := range list {
		line := formatLineWithSeparator(item.tokens, item.path, cfg.LinesSeparator)
		if item.approx {
			line = "~" + line
		}
		if _, err := fmt.Fprintln(os.Stdout, line); err != nil {
			return err
		}
	}
	if err := writeCache(); err != nil {
		return err
	}
	return printTiming()
}

func resolveTokensTarget(rootReal string, target string) (string, string, error) {
	if strings.TrimSpace(target) == "" {
		return "", "", nil
	}
	normalized := normalizeTokensPath(target)
	full, err := fetch.ResolvePathWithRoot(rootReal, normalized)
	if err != nil {
		return "", "", err
	}
	info, err := os.Stat(full)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", fmt.Errorf("path not found: %s", target)
		}
		return "", "", err
	}
	if info.IsDir() {
		return normalized, "", nil
	}
	return "", normalized, nil
}

func normalizeTokensPath(path string) string {
	trimmed := strings.TrimSpace(path)
	trimmed = strings.ReplaceAll(trimmed, "\\", "/")
	trimmed = strings.TrimPrefix(trimmed, "./")
	trimmed = strings.TrimPrefix(trimmed, "/")
	trimmed = strings.TrimSuffix(trimmed, "/")
	return trimmed
}

func tokensPathMatchesPrefix(path string, prefix string) bool {
	normalized := strings.ReplaceAll(path, "\\", "/")
	return normalized == prefix || strings.HasPrefix(normalized, prefix+"/")
}

func tokenCountForPath(rootReal string, relPath string, getTokenizer func() (*tiktoken.Tiktoken, error), allowApprox bool) (int, bool, bool, error) {
	fullPath, err := fetch.ResolvePathWithRoot(rootReal, relPath)
	if err != nil {
		return 0, false, false, err
	}
	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, false, true, nil
		}
		return 0, false, false, err
	}
	if info.IsDir() {
		return 0, false, true, nil
	}
	lowerRel := strings.ToLower(relPath)
	if profile.IsKnownBinaryExt(lowerRel) {
		return 0, false, true, nil
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return 0, false, false, err
	}
	if isBinaryData(data) {
		return 0, false, true, nil
	}
	size := int64(len(data))
	if allowApprox && size < smallTokenFileBytes {
		return approxTokenCount(size), true, false, nil
	}
	tke, err := getTokenizer()
	if err != nil {
		return 0, false, false, err
	}
	ids := tke.Encode(bytesToString(data), nil, nil)
	return len(ids), false, false, nil
}

func tokenCountForEntry(rootReal string, entry index.FileEntry, getTokenizer func() (*tiktoken.Tiktoken, error), allowApprox bool, cache map[string]tokenCacheEntry) (int, bool, bool, bool, error) {
	if cached, ok := cache[entry.Path]; ok && cacheMatches(entry, cached) {
		if cached.Skipped {
			return 0, false, true, false, nil
		}
		if allowApprox && entry.Size < smallTokenFileBytes {
			return approxTokenCount(entry.Size), true, false, false, nil
		}
		if !cached.Approx {
			return int(cached.Tokens), false, false, false, nil
		}
	}
	count, approx, skipped, err := tokenCountForPath(rootReal, entry.Path, getTokenizer, allowApprox)
	if err != nil {
		return 0, false, false, false, err
	}
	cache[entry.Path] = tokenCacheEntry{
		Path:    entry.Path,
		Size:    entry.Size,
		MTime:   entry.MTime,
		Hash64:  entry.Hash64,
		Tokens:  int64(count),
		Approx:  approx,
		Skipped: skipped,
	}
	return count, approx, skipped, true, nil
}

func approxTokenCount(size int64) int {
	return int(float64(size) / 3.25)
}

func computeMapTokens(content string) (int64, error) {
	var tke *tiktoken.Tiktoken
	var tkeErr error
	getTokenizer := func() (*tiktoken.Tiktoken, error) {
		if tke != nil || tkeErr != nil {
			return tke, tkeErr
		}
		tke, tkeErr = tiktoken.GetEncoding(tokenEncoding)
		return tke, tkeErr
	}
	tke, err := getTokenizer()
	if err != nil {
		return 0, err
	}
	ids := tke.Encode(content, nil, nil)
	return int64(len(ids)), nil
}

func isBinaryData(data []byte) bool {
	if bytes.IndexByte(data, 0) >= 0 {
		return true
	}
	return !utf8.Valid(data)
}

func bytesToString(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	return unsafe.String(&data[0], len(data))
}
