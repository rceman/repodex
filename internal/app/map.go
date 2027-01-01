package app

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/lang"
	golang "github.com/memkit/repodex/internal/lang/go"
	php "github.com/memkit/repodex/internal/lang/php"
	"github.com/memkit/repodex/internal/lang/python"
	rust "github.com/memkit/repodex/internal/lang/rust"
	svelte "github.com/memkit/repodex/internal/lang/svelte"
	ts "github.com/memkit/repodex/internal/lang/ts"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/scan"
	"github.com/memkit/repodex/internal/store"
	"github.com/memkit/repodex/internal/treesitter"
)

func runMap(root string, format string, mapPath string) error {
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	treesitter.SetCacheDir(root)
	configureSvelteFromConfig(cfg)
	content, tokens, err := buildMapWithTokens(root, format, cfg.CompressSingleLineRanges, cfg.MapSingleLineNoRange, mapPath)
	if err != nil {
		return err
	}
	if err := writeMapHeader(os.Stdout, content, tokens); err != nil {
		return err
	}
	_, err = io.WriteString(os.Stdout, content)
	return err
}

func runMapSnapshot(root string, format string, mapPath string) error {
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	treesitter.SetCacheDir(root)
	configureSvelteFromConfig(cfg)
	content, tokens, err := buildMapWithTokens(root, format, cfg.CompressSingleLineRanges, cfg.MapSingleLineNoRange, mapPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		return err
	}
	snapshotPath := mapSnapshotPath(root, mapPath)
	if err := os.WriteFile(snapshotPath, []byte(content), 0o644); err != nil {
		return err
	}
	if err := writeMapHeader(os.Stdout, content, tokens); err != nil {
		return err
	}
	_, err = io.WriteString(os.Stdout, content)
	return err
}

func runMapSnapshotSync(root string, format string, mapPath string, diffFull bool) error {
	cfg, err := loadRuntimeConfig(root)
	if err != nil {
		return err
	}
	treesitter.SetCacheDir(root)
	configureSvelteFromConfig(cfg)
	content, err := buildMap(root, format, cfg.CompressSingleLineRanges, cfg.MapSingleLineNoRange, mapPath)
	if err != nil {
		return err
	}
	snapshotPath := mapSnapshotPath(root, mapPath)
	snapshot, err := os.ReadFile(snapshotPath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
				return err
			}
			return os.WriteFile(snapshotPath, []byte(content), 0o644)
		}
		return err
	}
	diff, err := buildMapDiff(string(snapshot), content, diffFull)
	if err != nil {
		return err
	}
	if diff == "" {
		return nil
	}
	compareText := content
	if !diffFull {
		compareText = buildCompactMapText(content)
	}
	if countNonEmptyLines(diff) > countNonEmptyLines(compareText) {
		_, err := fmt.Fprintln(os.Stdout, "run `repodex map` ; broken sync")
		return err
	}
	if _, err := io.WriteString(os.Stdout, diff); err != nil {
		return err
	}
	if err := os.MkdirAll(store.Dir(root), 0o755); err != nil {
		return err
	}
	return os.WriteFile(snapshotPath, []byte(content), 0o644)
}

func buildMap(root string, format string, compressRanges bool, noRangeSeparator bool, mapPath string) (string, error) {
	result, err := buildMapInternal(root, format, compressRanges, noRangeSeparator, mapPath)
	if err != nil {
		return "", err
	}
	return result.content, nil
}

func buildMapWithTokens(root string, format string, compressRanges bool, noRangeSeparator bool, mapPath string) (string, int64, error) {
	result, err := buildMapInternal(root, format, compressRanges, noRangeSeparator, mapPath)
	if err != nil {
		return "", 0, err
	}
	tokens, err := resolveMapTokens(root, mapTokensKey, mapHash16(result.content), result.content)
	if err != nil {
		return "", 0, err
	}
	return result.content, tokens, nil
}

type mapBuildResult struct {
	content string
}

func buildMapInternal(root string, format string, compressRanges bool, noRangeSeparator bool, mapPath string) (mapBuildResult, error) {
	if err := ensureIndex(root); err != nil {
		return mapBuildResult{}, err
	}
	if _, err := store.LoadMeta(store.MetaPath(root)); err != nil {
		return mapBuildResult{}, err
	}
	entries, err := index.LoadFileEntries(store.FilesPath(root))
	if err != nil {
		return mapBuildResult{}, err
	}
	allow, err := loadPreviewAllow(root)
	if err != nil {
		return mapBuildResult{}, err
	}
	var matcher scan.IgnoreMatcher
	hasMatcher := false
	userCfg, _, err := config.LoadUserConfig(store.ConfigPath(root))
	if err != nil {
		if !os.IsNotExist(err) {
			return mapBuildResult{}, err
		}
	} else {
		cfg, profiles, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
		if err != nil {
			return mapBuildResult{}, err
		}
		rules, err := profile.BuildEffectiveRules(root, profiles, cfg)
		if err != nil {
			return mapBuildResult{}, err
		}
		matcher = scan.NewIgnoreMatcher(rules.ScanIgnore)
		hasMatcher = true
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, entry.Path)
	}
	sort.Strings(paths)

	scopePrefix := normalizeMapPath(mapPath)

	var builder strings.Builder
	for _, path := range paths {
		if scopePrefix != "" && !matchesMapScope(path, scopePrefix) {
			continue
		}
		if hasMatcher && matcher.ShouldIgnore(path, false) {
			continue
		}
		if shouldSkipVendor(path, allow) {
			continue
		}
		fullPath := filepath.Join(root, path)
		lineCount, err := countLines(fullPath)
		if err != nil {
			return mapBuildResult{}, err
		}
		if _, err := fmt.Fprintf(&builder, "-%s:%d\n", path, lineCount); err != nil {
			return mapBuildResult{}, err
		}
		ext := strings.ToLower(filepath.Ext(path))
		switch ext {
		case ".go", ".php", ".py", ".pyi", ".pyw", ".rs", ".svelte", ".ts", ".tsx":
			src, err := os.ReadFile(fullPath)
			if err != nil {
				return mapBuildResult{}, err
			}
			var entries []lang.StructureEntry
			switch ext {
			case ".go":
				entries, err = golang.GoStructureExtractor{}.Structure(path, src)
			case ".php":
				entries, err = php.PHPStructureExtractor{}.Structure(path, src)
			case ".svelte":
				entries, err = svelte.SvelteStructureExtractor{}.Structure(path, src)
			case ".rs":
				entries, err = rust.RustStructureExtractor{}.Structure(path, src)
			case ".ts", ".tsx":
				entries, err = ts.TSStructureExtractor{}.Structure(path, src)
			default:
				entries, err = python.PythonStructureExtractor{}.Structure(path, src)
			}
			if err != nil {
				return mapBuildResult{}, err
			}
			if err := writeStructureEntries(&builder, entries, format, compressRanges, noRangeSeparator); err != nil {
				return mapBuildResult{}, err
			}
		}
	}
	return mapBuildResult{
		content: builder.String(),
	}, nil
}

func normalizeMapPath(value string) string {
	if value == "" {
		return ""
	}
	normalized := filepath.ToSlash(strings.TrimSpace(value))
	normalized = strings.TrimPrefix(normalized, "./")
	normalized = strings.TrimSuffix(normalized, "/")
	if normalized == "." {
		return ""
	}
	return normalized
}

func matchesMapScope(path string, scope string) bool {
	if path == scope {
		return true
	}
	return strings.HasPrefix(path, scope+"/")
}

func mapSnapshotPath(root string, mapPath string) string {
	if mapPath == "" {
		return store.MapSnapshotPath(root)
	}
	normalized := normalizeMapPath(mapPath)
	if normalized == "" {
		return store.MapSnapshotPath(root)
	}
	return store.MapSnapshotPathFor(root, normalized)
}

func resolveMapTokens(root string, key string, mapHash string, content string) (int64, error) {
	cache, err := loadMapTokensCache(root)
	if err != nil {
		return 0, err
	}
	if cached, ok := cache[key]; ok && cached.Hash == mapHash {
		return cached.Tokens, nil
	}
	tokens, err := computeMapTokens(content)
	if err != nil {
		return 0, err
	}
	cache[key] = mapTokensEntry{
		Hash:   mapHash,
		Tokens: tokens,
	}
	if err := writeMapTokensCache(root, cache); err != nil {
		return 0, err
	}
	return tokens, nil
}

func writeMapHeader(w io.Writer, content string, tokens int64) error {
	_, err := fmt.Fprintf(w, ">map_hash=%s tokens%d\n", mapHash16(content), tokens)
	return err
}

func mapHash16(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])[:16]
}

func countNonEmptyLines(text string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		count++
	}
	return count
}

func writeStructureEntries(w io.Writer, entries []lang.StructureEntry, format string, compressRanges bool, noRangeSeparator bool) error {
	for _, entry := range entries {
		line := formatStructureEntryLine(entry, format, compressRanges, noRangeSeparator)
		if _, err := fmt.Fprintf(w, "%s\n", line); err != nil {
			return err
		}
	}
	return nil
}

func shouldSkipVendor(path string, allow profile.PreviewAllow) bool {
	if !isVendorPath(path) {
		return false
	}
	return !allow.PreviewAllowed(path)
}

func isVendorPath(path string) bool {
	normalized := filepath.ToSlash(path)
	if strings.HasPrefix(normalized, "vendor/") {
		return true
	}
	return strings.Contains(normalized, "/vendor/")
}

func buildMapDiff(oldMap, newMap string, full bool) (string, error) {
	if full {
		return buildMapDiffFull(oldMap, newMap)
	}
	return buildMapDiffCompact(oldMap, newMap)
}

func buildMapDiffFull(oldMap, newMap string) (string, error) {
	oldParsed, err := parseMapText(oldMap)
	if err != nil {
		return "", err
	}
	newParsed, err := parseMapText(newMap)
	if err != nil {
		return "", err
	}

	paths := make([]string, 0, len(oldParsed)+len(newParsed))
	seen := make(map[string]struct{})
	for path := range oldParsed {
		seen[path] = struct{}{}
	}
	for path := range newParsed {
		seen[path] = struct{}{}
	}
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	var builder strings.Builder
	for _, path := range paths {
		removed, added := diffEntryLines(oldParsed[path], newParsed[path])
		if len(removed) == 0 && len(added) == 0 {
			continue
		}
		if _, err := fmt.Fprintf(&builder, "@@ -%s\n", path); err != nil {
			return "", err
		}
		for _, line := range removed {
			if _, err := fmt.Fprintf(&builder, "- %s\n", line); err != nil {
				return "", err
			}
		}
		for _, line := range added {
			if _, err := fmt.Fprintf(&builder, "+ %s\n", line); err != nil {
				return "", err
			}
		}
	}
	return builder.String(), nil
}

type mapEntry struct {
	raw        string
	rangeToken string
	kind       string
	name       string
	receiver   string
	signature  string
}

type mapEntries struct {
	lineCount int
	hasLines  bool
	entries   []mapEntry
}

func buildMapDiffCompact(oldMap, newMap string) (string, error) {
	oldParsed, err := parseMapEntries(oldMap)
	if err != nil {
		return "", err
	}
	newParsed, err := parseMapEntries(newMap)
	if err != nil {
		return "", err
	}

	paths := make([]string, 0, len(oldParsed)+len(newParsed))
	seen := make(map[string]struct{})
	for path := range oldParsed {
		seen[path] = struct{}{}
	}
	for path := range newParsed {
		seen[path] = struct{}{}
	}
	for path := range seen {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	var builder strings.Builder
	for _, path := range paths {
		block := buildCompactDiffBlock(oldParsed[path], newParsed[path])
		if block == "" {
			continue
		}
		if _, err := fmt.Fprintf(&builder, "@@ -%s\n", path); err != nil {
			return "", err
		}
		builder.WriteString(block)
	}
	return builder.String(), nil
}

func buildCompactDiffBlock(oldEntries mapEntries, newEntries mapEntries) string {
	oldGroups := groupEntries(oldEntries.entries)
	newGroups := groupEntries(newEntries.entries)

	keys := make([]string, 0, len(oldGroups)+len(newGroups))
	seen := make(map[string]struct{})
	for key := range oldGroups {
		seen[key] = struct{}{}
	}
	for key := range newGroups {
		seen[key] = struct{}{}
	}
	for key := range seen {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var lines []string
	for _, key := range keys {
		oldList := oldGroups[key]
		newList := newGroups[key]

		oldBySig := groupBySignature(oldList)
		newBySig := groupBySignature(newList)

		for sig, olds := range oldBySig {
			news := newBySig[sig]
			minCount := len(olds)
			if len(news) < minCount {
				minCount = len(news)
			}
			for i := 0; i < minCount; i++ {
				oldEntry := olds[i]
				newEntry := news[i]
				if oldEntry.rangeToken != newEntry.rangeToken {
					lines = append(lines, fmt.Sprintf("~ %s %s", newEntry.rangeToken, entryDisplay(newEntry)))
				}
			}
			oldBySig[sig] = olds[minCount:]
			newBySig[sig] = news[minCount:]
		}

		remainingOld := flattenBySig(oldBySig)
		remainingNew := flattenBySig(newBySig)

		minCount := len(remainingOld)
		if len(remainingNew) < minCount {
			minCount = len(remainingNew)
		}
		for i := 0; i < minCount; i++ {
			oldEntry := remainingOld[i]
			newEntry := remainingNew[i]
			diffTokens := signatureTokenDiff(oldEntry, newEntry)
			if diffTokens == "" {
				lines = append(lines, fmt.Sprintf("~ %s %s", newEntry.rangeToken, entryDisplay(newEntry)))
				continue
			}
			lines = append(lines, fmt.Sprintf("= %s %s%s", newEntry.rangeToken, entryDisplay(newEntry), diffTokens))
		}

		for _, oldEntry := range remainingOld[minCount:] {
			lines = append(lines, fmt.Sprintf("- %s %s", oldEntry.rangeToken, entryDisplay(oldEntry)))
		}
		for _, newEntry := range remainingNew[minCount:] {
			lines = append(lines, fmt.Sprintf("+ %s %s", newEntry.rangeToken, entryDisplay(newEntry)))
		}
	}

	if oldEntries.hasLines || newEntries.hasLines {
		if oldEntries.lineCount != newEntries.lineCount {
			if newEntries.hasLines {
				if newEntries.lineCount > oldEntries.lineCount {
					lines = append(lines, fmt.Sprintf("+ lines=%d", newEntries.lineCount))
				} else {
					lines = append(lines, fmt.Sprintf("- lines=%d", newEntries.lineCount))
				}
			} else if oldEntries.hasLines {
				lines = append(lines, fmt.Sprintf("- lines=%d", oldEntries.lineCount))
			}
		}
	}

	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

func groupEntries(entries []mapEntry) map[string][]mapEntry {
	out := make(map[string][]mapEntry)
	for _, entry := range entries {
		out[mapEntryKey(entry)] = append(out[mapEntryKey(entry)], entry)
	}
	return out
}

func groupBySignature(entries []mapEntry) map[string][]mapEntry {
	out := make(map[string][]mapEntry)
	for _, entry := range entries {
		out[entry.signature] = append(out[entry.signature], entry)
	}
	return out
}

func flattenBySig(entries map[string][]mapEntry) []mapEntry {
	out := make([]mapEntry, 0)
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		out = append(out, entries[key]...)
	}
	return out
}

func mapEntryKey(entry mapEntry) string {
	if entry.kind == "" {
		return entry.raw
	}
	if entry.kind == "func" && entry.receiver != "" {
		return "func:" + entry.receiver + "." + entry.name
	}
	if entry.name != "" {
		return entry.kind + ":" + entry.name
	}
	return entry.kind + ":" + entry.raw
}

func entryDisplay(entry mapEntry) string {
	if entry.kind == "" {
		return entry.raw
	}
	name := entry.name
	if entry.kind == "func" && entry.receiver != "" {
		name = entry.receiver + "." + name
	}
	if name == "" {
		return entry.kind
	}
	return entry.kind + " " + name
}

func signatureTokenDiff(oldEntry mapEntry, newEntry mapEntry) string {
	oldParams := extractSignatureParams(oldEntry.signature)
	newParams := extractSignatureParams(newEntry.signature)
	if len(oldParams) == 0 && len(newParams) == 0 {
		return ""
	}
	oldByName := make(map[string]paramSpec, len(oldParams))
	for _, param := range oldParams {
		oldByName[param.name] = param
	}
	newByName := make(map[string]paramSpec, len(newParams))
	for _, param := range newParams {
		newByName[param.name] = param
	}
	added := make([]string, 0)
	removed := make([]string, 0)
	for name, param := range newByName {
		if oldParam, ok := oldByName[name]; ok {
			if oldParam.typ != param.typ && param.typ != "" && oldParam.typ != "" {
				added = append(added, formatParamChange("+", param))
				removed = append(removed, formatParamChange("-", oldParam))
			}
			continue
		}
		added = append(added, formatParamChange("+", param))
	}
	for name, param := range oldByName {
		if _, ok := newByName[name]; !ok {
			removed = append(removed, formatParamChange("-", param))
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	if len(added) == 0 && len(removed) == 0 {
		return ""
	}
	var b strings.Builder
	for _, token := range added {
		b.WriteString(" ")
		b.WriteString(token)
	}
	for _, token := range removed {
		b.WriteString(" ")
		b.WriteString(token)
	}
	return b.String()
}

type paramSpec struct {
	name string
	typ  string
}

func extractSignatureParams(signature string) []paramSpec {
	signature = strings.TrimSpace(signature)
	if signature == "" {
		return nil
	}
	start := strings.Index(signature, "(")
	if start == -1 {
		return extractParamsFromTokens(signature)
	}
	end := strings.Index(signature[start:], ")")
	if end == -1 {
		return extractParamsFromTokens(signature)
	}
	end += start
	paramBlock := strings.TrimSpace(signature[start+1 : end])
	if paramBlock == "" {
		return nil
	}
	parts := splitParams(paramBlock)
	return buildParamSpecs(parts)
}

func splitParams(value string) []string {
	raw := strings.Split(value, ",")
	out := make([]string, 0, len(raw))
	for _, part := range raw {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func extractParamsFromTokens(signature string) []paramSpec {
	fields := strings.Fields(signature)
	if len(fields) == 0 {
		return nil
	}
	parts := make([]string, 0, len(fields))
	for i := 0; i < len(fields); i++ {
		part := fields[i]
		if strings.Contains(part, ":") {
			parts = append(parts, part)
			continue
		}
		if i+1 < len(fields) {
			parts = append(parts, part+" "+fields[i+1])
			i++
		} else {
			parts = append(parts, part)
		}
	}
	return buildParamSpecs(parts)
}

func buildParamSpecs(parts []string) []paramSpec {
	params := make([]paramSpec, 0, len(parts))
	for _, part := range parts {
		name, typ := splitParam(part)
		if name == "" {
			continue
		}
		params = append(params, paramSpec{name: name, typ: typ})
	}
	return params
}

func splitParam(value string) (string, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ""
	}
	if strings.Contains(value, ":") {
		parts := strings.SplitN(value, ":", 2)
		name := strings.TrimSpace(parts[0])
		typ := strings.TrimSpace(parts[1])
		return name, typ
	}
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return "", ""
	}
	name := fields[0]
	typ := ""
	if len(fields) > 1 {
		typ = strings.Join(fields[1:], " ")
	}
	return name, typ
}

func formatParamChange(prefix string, param paramSpec) string {
	if param.typ == "" {
		return prefix + param.name
	}
	return prefix + param.name + " " + param.typ
}

func parseMapEntries(text string) (map[string]mapEntries, error) {
	out := make(map[string]mapEntries)
	scanner := bufio.NewScanner(strings.NewReader(text))
	current := ""
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "-") {
			header := strings.TrimPrefix(line, "-")
			path, lineCount, ok := parseMapHeader(header)
			current = path
			entry := out[current]
			if ok {
				entry.lineCount = lineCount
				entry.hasLines = true
			}
			out[current] = entry
			continue
		}
		if current == "" {
			continue
		}
		entry := out[current]
		if strings.HasPrefix(line, "lines=") {
			value := strings.TrimPrefix(line, "lines=")
			if count, err := strconv.Atoi(value); err == nil && count >= 0 {
				entry.lineCount = count
				entry.hasLines = true
			}
			out[current] = entry
			continue
		}
		entry.entries = append(entry.entries, parseMapEntry(line))
		out[current] = entry
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func parseMapEntry(line string) mapEntry {
	entry := mapEntry{raw: line}
	fields := strings.Fields(line)
	if len(fields) < 2 || !isRangeToken(fields[0]) {
		return entry
	}
	entry.rangeToken = fields[0]
	rest := strings.TrimSpace(line[len(fields[0]):])
	if rest == "" {
		return entry
	}
	if strings.HasPrefix(rest, "func") {
		entry.kind = "func"
		rest = strings.TrimSpace(rest[len("func"):])
		receiver, afterReceiver := splitReceiver(rest)
		if receiver != "" {
			entry.receiver = receiverType(receiver)
			rest = strings.TrimSpace(afterReceiver)
		}
		name, signature := splitNameAndSignature(rest)
		entry.name = name
		entry.signature = signature
		return entry
	}
	kind, name, signature := splitKindNameSignature(rest)
	entry.kind = kind
	entry.name = name
	entry.signature = signature
	return entry
}

func splitReceiver(value string) (string, string) {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "(") {
		return "", value
	}
	closeIdx := strings.Index(value, ")")
	if closeIdx == -1 {
		return "", value
	}
	receiver := strings.TrimSpace(value[1:closeIdx])
	rest := strings.TrimSpace(value[closeIdx+1:])
	return receiver, rest
}

func splitNameAndSignature(value string) (string, string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ""
	}
	nameEnd := strings.IndexFunc(value, func(r rune) bool {
		return r == '(' || r == ' ' || r == '\t'
	})
	if nameEnd == -1 {
		return value, ""
	}
	name := strings.TrimSpace(value[:nameEnd])
	signature := strings.TrimSpace(value[nameEnd:])
	return name, signature
}

func splitKindNameSignature(value string) (string, string, string) {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return "", "", ""
	}
	kind := fields[0]
	if len(fields) == 1 {
		return kind, "", ""
	}
	name := fields[1]
	restIdx := strings.Index(value, name)
	if restIdx == -1 {
		return kind, name, ""
	}
	signature := strings.TrimSpace(value[restIdx+len(name):])
	return kind, name, signature
}

func parseMapText(text string) (map[string][]string, error) {
	out := make(map[string][]string)
	scanner := bufio.NewScanner(strings.NewReader(text))
	current := ""
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "-") {
			header := strings.TrimPrefix(line, "-")
			path, lineCount, ok := parseMapHeader(header)
			current = path
			if _, ok := out[current]; !ok {
				out[current] = nil
			}
			if ok {
				out[current] = append(out[current], fmt.Sprintf("lines=%d", lineCount))
			}
			continue
		}
		if current == "" {
			continue
		}
		out[current] = append(out[current], line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func buildCompactMapText(text string) string {
	parsed, err := parseMapEntries(text)
	if err != nil {
		return text
	}
	paths := make([]string, 0, len(parsed))
	for path := range parsed {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	var builder strings.Builder
	for _, path := range paths {
		if _, err := fmt.Fprintf(&builder, "-%s\n", path); err != nil {
			return text
		}
		entry := parsed[path]
		if entry.hasLines {
			builder.WriteString(fmt.Sprintf("lines=%d\n", entry.lineCount))
		}
		for _, line := range entry.entries {
			builder.WriteString(line.rangeToken)
			builder.WriteString(" ")
			builder.WriteString(entryDisplay(line))
			builder.WriteString("\n")
		}
	}
	return builder.String()
}

func parseMapHeader(header string) (string, int, bool) {
	idx := strings.LastIndex(header, ":")
	if idx == -1 {
		return header, 0, false
	}
	value := header[idx+1:]
	if value == "" {
		return header, 0, false
	}
	count, err := strconv.Atoi(value)
	if err != nil {
		return header, 0, false
	}
	if count < 0 {
		return header, 0, false
	}
	return header[:idx], count, true
}

func diffEntryLines(oldLines, newLines []string) ([]string, []string) {
	oldSet := make(map[string]struct{}, len(oldLines))
	for _, line := range oldLines {
		oldSet[line] = struct{}{}
	}
	newSet := make(map[string]struct{}, len(newLines))
	for _, line := range newLines {
		newSet[line] = struct{}{}
	}
	removed := make([]string, 0)
	for _, line := range oldLines {
		if _, ok := newSet[line]; !ok {
			removed = append(removed, line)
		}
	}
	added := make([]string, 0)
	for _, line := range newLines {
		if _, ok := oldSet[line]; !ok {
			added = append(added, line)
		}
	}
	sort.Strings(removed)
	sort.Strings(added)
	return removed, added
}
