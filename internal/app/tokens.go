package app

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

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

func runTokens(root string, target string) error {
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	entries, err := index.LoadFileEntries(store.FilesPath(root))
	if err != nil {
		return err
	}
	prefix, file, err := resolveTokensTarget(root, target)
	if err != nil {
		return err
	}
	indexed := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		indexed[entry.Path] = struct{}{}
	}

	var tke *tiktoken.Tiktoken
	var tkeErr error
	getTokenizer := func() (*tiktoken.Tiktoken, error) {
		if tke != nil || tkeErr != nil {
			return tke, tkeErr
		}
		tke, tkeErr = tiktoken.GetEncoding(tokenEncoding)
		return tke, tkeErr
	}

	if file != "" {
		if _, ok := indexed[file]; !ok {
			return fmt.Errorf("file not indexed: %s", file)
		}
		count, approx, skipped, err := tokenCountForPath(root, file, getTokenizer, false)
		if err != nil {
			return err
		}
		if skipped {
			return fmt.Errorf("file not eligible for token count: %s", file)
		}
		if approx {
			_, err = fmt.Fprintf(os.Stdout, "~%d\n", count)
			return err
		}
		_, err = fmt.Fprintln(os.Stdout, count)
		return err
	}

	list := make([]tokenEntry, 0, len(entries))
	for _, entry := range entries {
		if prefix != "" && !tokensPathMatchesPrefix(entry.Path, prefix) {
			continue
		}
		count, approx, skipped, err := tokenCountForPath(root, entry.Path, getTokenizer, true)
		if err != nil {
			return err
		}
		if skipped {
			continue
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
	return nil
}

func resolveTokensTarget(root string, target string) (string, string, error) {
	if strings.TrimSpace(target) == "" {
		return "", "", nil
	}
	normalized := normalizeTokensPath(target)
	full, err := fetch.ResolvePath(root, normalized)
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

func tokenCountForPath(root string, relPath string, getTokenizer func() (*tiktoken.Tiktoken, error), allowApprox bool) (int, bool, bool, error) {
	fullPath, err := fetch.ResolvePath(root, relPath)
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
	isBinary, err := profile.IsBinarySniff(fullPath, 4096)
	if err != nil && err != io.EOF {
		return 0, false, false, err
	}
	if isBinary {
		return 0, false, true, nil
	}
	size := info.Size()
	if allowApprox && size < smallTokenFileBytes {
		return int(float64(size) / 3.25), true, false, nil
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return 0, false, false, err
	}
	tke, err := getTokenizer()
	if err != nil {
		return 0, false, false, err
	}
	ids := tke.Encode(string(data), nil, nil)
	return len(ids), false, false, nil
}
