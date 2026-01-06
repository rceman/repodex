package app

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/lang/factory"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/scan"
	"github.com/memkit/repodex/internal/search"
	"github.com/memkit/repodex/internal/store"
)

const (
	hitsPerGroup = 6
	pageCap      = 12
)

const (
	matchHigh = iota
	matchMid
	matchLow
)

type qEntry struct {
	Path string
	Line uint32
	Text string
}

func runSearch(root string, q string, filterKind string, wordsOnly bool, matchCase bool, extFilter string, extFilterProvided bool, page int, qPath string, sections bool) error {
	if q == "" {
		return fmt.Errorf("query cannot be empty")
	}
	if page < 1 {
		page = 1
	}

	cfg, profiles, rules, err := loadSearchState(root)
	if err != nil {
		return err
	}
	if len(profiles) == 0 {
		return fmt.Errorf("profiles are required in .repodex.json")
	}
	idxExts := indexableExts(profiles[0])

	var allowedIdxExts map[string]struct{}
	if extFilterProvided {
		spec, err := search.ParseExtFilter(extFilter)
		if err != nil {
			return fmt.Errorf("invalid ext filter: %v", err)
		}
		defaultExts := setKeys(idxExts)
		allowedIdxExts = search.AllowedExtsFromSpec(defaultExts, spec)
	} else {
		allowedIdxExts = idxExts
	}

	idxEntries, err := indexEntries(root, q, cfg, filterKind, wordsOnly, matchCase, allowedIdxExts)
	if err != nil {
		return err
	}

	var grepAllowed map[string]struct{}
	if extFilterProvided {
		grepAllowed = allowedIdxExts
	}
	grepEntries, err := grepEntries(root, rules, q, grepAllowed)
	if err != nil {
		return err
	}

	pathPrefix := normalizePathPrefix(qPath)
	if pathPrefix != "" {
		idxEntries = filterEntriesByPath(idxEntries, pathPrefix)
		grepEntries = filterEntriesByPath(grepEntries, pathPrefix)
	}

	out, err := renderQPage(q, page, idxEntries, grepEntries, idxExts, sections)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprint(os.Stdout, out); err != nil {
		return err
	}
	return nil
}

func loadSearchState(root string) (config.Config, []string, profile.EffectiveRules, error) {
	userCfg, _, err := config.LoadUserConfig(store.ConfigPath(root))
	if err != nil {
		return config.Config{}, nil, profile.EffectiveRules{}, err
	}
	cfg, profiles, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
	if err != nil {
		return config.Config{}, nil, profile.EffectiveRules{}, err
	}
	rules, err := profile.BuildEffectiveRules(root, profiles, cfg)
	if err != nil {
		return config.Config{}, nil, profile.EffectiveRules{}, err
	}
	cfg = profile.ApplyRules(cfg, rules)
	return cfg, profiles, rules, nil
}

func indexableExts(profileID string) map[string]struct{} {
	extMap := factory.ExtensionMapForProfiles([]string{profileID})
	out := make(map[string]struct{}, len(extMap))
	for ext := range extMap {
		normalized := normalizeExtToken(ext)
		if normalized != "" {
			out[normalized] = struct{}{}
		}
	}
	return out
}

func indexEntries(root string, q string, cfg config.Config, filterKind string, wordsOnly bool, matchCase bool, allowedExts map[string]struct{}) ([]qEntry, error) {
	if len(allowedExts) == 0 {
		return nil, nil
	}
	queries := splitOrQueries(q)
	if len(queries) == 0 {
		return nil, nil
	}
	chunks, err := index.LoadChunkEntries(store.ChunksPath(root))
	if err != nil {
		return nil, err
	}
	terms, _, err := index.LoadTerms(store.TermsPath(root))
	if err != nil {
		return nil, err
	}
	postings, err := index.LoadPostings(store.PostingsPath(root))
	if err != nil {
		return nil, err
	}
	opts := search.Options{
		TopK:        0,
		MaxPerFile:  0,
		Scope:       false,
		FilterKind:  filterKind,
		WordsOnly:   wordsOnly,
		MatchCase:   matchCase,
		AllowedExts: allowedExts,
	}
	entries := make([]qEntry, 0, 64)
	seen := make(map[string]struct{})
	for _, term := range queries {
		results, _, err := search.SearchWithIndexSummary(root, cfg, chunks, nil, terms, postings, term, opts)
		if err != nil {
			return nil, err
		}
		entries = appendEntriesFromResults(entries, seen, results)
	}
	return entries, nil
}

func grepEntries(root string, rules profile.EffectiveRules, q string, allowedExts map[string]struct{}) ([]qEntry, error) {
	if strings.TrimSpace(q) == "" {
		return nil, nil
	}
	includeExts := extSetToSuffixes(allowedExts)
	refs, err := scan.WalkRefsWithExts(root, rules, includeExts)
	if err != nil {
		return nil, err
	}

	var entries []qEntry
	for _, ref := range refs {
		file, err := os.Open(ref.AbsPath)
		if err != nil {
			return nil, err
		}
		scanner := bufio.NewScanner(file)
		bufSize := maxScanLineSize(rules.ScanSettings.MaxTextFileSizeBytes)
		scanner.Buffer(make([]byte, 0, 64*1024), bufSize)
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := strings.TrimRight(scanner.Text(), "\r")
			if !grepPhraseMatch(q, line) {
				continue
			}
			entries = append(entries, qEntry{
				Path: ref.RelPath,
				Line: uint32(lineNum),
				Text: baseCodeLine(line),
			})
		}
		if err := scanner.Err(); err != nil {
			_ = file.Close()
			return nil, err
		}
		if err := file.Close(); err != nil {
			return nil, err
		}
	}
	return entries, nil
}

func renderQPage(query string, page int, idxEntries []qEntry, grepEntries []qEntry, idxExts map[string]struct{}, sections bool) (string, error) {
	if page < 1 {
		page = 1
	}
	filteredGrep := filterGrepEntries(query, grepEntries)
	filteredIdx := filterIdxEntries(query, idxEntries)
	dedupedIdx := dedupIdxEntries(filteredIdx, filteredGrep)
	orderedIdx := orderStream(query, dedupedIdx, idxExts)
	orderedGrep := orderStream(query, filteredGrep, idxExts)

	totalHits := len(orderedIdx) + len(orderedGrep)
	idxPage, grepPage, idxStart, idxEnd, grepStart, grepEnd, hasNext := pageStreams(orderedIdx, orderedGrep, page)

	var b strings.Builder
	_, _ = fmt.Fprintf(&b, ">hits=%d", totalHits)
	if hasNext {
		_, _ = fmt.Fprintf(&b, " next=p:%d", page+1)
	}
	_, _ = b.WriteString("\n")

	if sections {
		writeSectionHeader(&b, "idx", len(orderedIdx), idxStart, idxEnd)
		writeGroupedEntries(&b, idxPage)

		writeSectionHeader(&b, "grep", len(orderedGrep), grepStart, grepEnd)
		writeGroupedEntries(&b, grepPage)
	} else {
		writeGroupedEntries(&b, idxPage)
		if len(idxPage) > 0 && len(grepPage) > 0 {
			_, _ = b.WriteString("~\n")
		}
		writeGroupedEntries(&b, grepPage)
	}

	return b.String(), nil
}

func writeSectionHeader(b *strings.Builder, label string, total int, start int, end int) {
	if total == 0 {
		_, _ = fmt.Fprintf(b, ">%s 0/0\n", label)
		return
	}
	if start == 0 || end == 0 {
		_, _ = fmt.Fprintf(b, ">%s 0/%d\n", label, total)
		return
	}
	_, _ = fmt.Fprintf(b, ">%s %d-%d/%d\n", label, start, end, total)
}

func writeGroupedEntries(b *strings.Builder, entries []qEntry) {
	lastPath := ""
	for _, entry := range entries {
		if entry.Path != lastPath {
			_, _ = fmt.Fprintf(b, "-%s\n", entry.Path)
			lastPath = entry.Path
		}
		_, _ = fmt.Fprintf(b, "%d: %s\n", entry.Line, entry.Text)
	}
}

func pageStreams(idx []qEntry, grep []qEntry, page int) ([]qEntry, []qEntry, int, int, int, int, bool) {
	idxPos := 0
	grepPos := 0
	for p := 1; p <= page; p++ {
		idxRemaining := len(idx) - idxPos
		grepRemaining := len(grep) - grepPos
		idxTake := minInt(hitsPerGroup, idxRemaining)
		grepTake := minInt(hitsPerGroup, grepRemaining)
		slots := pageCap - (idxTake + grepTake)
		if slots > 0 {
			if idxTake < hitsPerGroup {
				extra := minInt(slots, grepRemaining-grepTake)
				grepTake += extra
				slots -= extra
			}
			if slots > 0 && grepTake < hitsPerGroup {
				extra := minInt(slots, idxRemaining-idxTake)
				idxTake += extra
			}
		}

		if p == page {
			idxPage := idx[idxPos : idxPos+idxTake]
			grepPage := grep[grepPos : grepPos+grepTake]
			idxStart, idxEnd := boundsForPage(idxPos, idxTake)
			grepStart, grepEnd := boundsForPage(grepPos, grepTake)
			hasNext := idxPos+idxTake < len(idx) || grepPos+grepTake < len(grep)
			return idxPage, grepPage, idxStart, idxEnd, grepStart, grepEnd, hasNext
		}
		idxPos += idxTake
		grepPos += grepTake
	}

	return nil, nil, 0, 0, 0, 0, false
}

func boundsForPage(pos int, count int) (int, int) {
	if count == 0 {
		return 0, 0
	}
	start := pos + 1
	end := pos + count
	return start, end
}

func dedupIdxEntries(idxEntries []qEntry, grepEntries []qEntry) []qEntry {
	if len(idxEntries) == 0 {
		return nil
	}
	grepKeys := make(map[string]struct{}, len(grepEntries))
	for _, entry := range grepEntries {
		grepKeys[entryKey(entry.Path, entry.Line)] = struct{}{}
	}
	out := make([]qEntry, 0, len(idxEntries))
	for _, entry := range idxEntries {
		if _, ok := grepKeys[entryKey(entry.Path, entry.Line)]; ok {
			continue
		}
		out = append(out, entry)
	}
	return out
}

func orderStream(query string, entries []qEntry, idxExts map[string]struct{}) []qEntry {
	if len(entries) == 0 {
		return nil
	}
	type bucket struct {
		high []qEntry
		mid  []qEntry
		low  []qEntry
	}
	ranks := map[int]*bucket{
		1: {high: []qEntry{}, mid: []qEntry{}, low: []qEntry{}},
		2: {high: []qEntry{}, mid: []qEntry{}, low: []qEntry{}},
		3: {high: []qEntry{}, mid: []qEntry{}, low: []qEntry{}},
	}
	for _, entry := range entries {
		rank := entryRank(entry.Path, idxExts)
		match := matchRank(query, entry.Text)
		switch match {
		case matchHigh:
			ranks[rank].high = append(ranks[rank].high, entry)
		case matchMid:
			ranks[rank].mid = append(ranks[rank].mid, entry)
		default:
			ranks[rank].low = append(ranks[rank].low, entry)
		}
	}

	out := make([]qEntry, 0, len(entries))
	for _, rank := range []int{1, 2, 3} {
		b := ranks[rank]
		sortEntries(b.high)
		sortEntries(b.mid)
		sortEntries(b.low)
		out = append(out, mixBuckets(b.high, b.mid, b.low)...)
	}
	return out
}

func entryRank(path string, idxExts map[string]struct{}) int {
	if strings.HasSuffix(path, "_test.go") {
		return 2
	}
	if isIndexablePath(path, idxExts) {
		return 1
	}
	return 3
}

func matchRank(query string, text string) int {
	queries := splitOrQueries(query)
	if len(queries) == 0 {
		return matchLow
	}
	best := matchLow
	for _, term := range queries {
		rank := matchRankSingle(term, text)
		if rank < best {
			best = rank
			if best == matchHigh {
				break
			}
		}
	}
	return best
}

func mixBuckets(high []qEntry, mid []qEntry, low []qEntry) []qEntry {
	out := make([]qEntry, 0, len(high)+len(mid)+len(low))
	for len(high)+len(mid)+len(low) > 0 {
		block := make([]qEntry, 0, hitsPerGroup)

		block, high = takeFrom(block, high, 3)
		if len(block) < 3 {
			need := 3 - len(block)
			block, mid = takeFrom(block, mid, need)
			need = 3 - len(block)
			if need > 0 {
				block, low = takeFrom(block, low, need)
			}
		}

		block, mid = takeFrom(block, mid, 2)
		if len(block) < 5 {
			need := 5 - len(block)
			block, low = takeFrom(block, low, need)
		}

		block, low = takeFrom(block, low, 1)
		if len(block) < 6 {
			need := 6 - len(block)
			block, mid = takeFrom(block, mid, need)
			need = 6 - len(block)
			if need > 0 {
				block, high = takeFrom(block, high, need)
			}
		}

		out = append(out, block...)
	}
	return out
}

func takeFrom(dst []qEntry, src []qEntry, count int) ([]qEntry, []qEntry) {
	if count <= 0 || len(src) == 0 {
		return dst, src
	}
	if count > len(src) {
		count = len(src)
	}
	dst = append(dst, src[:count]...)
	return dst, src[count:]
}

func sortEntries(entries []qEntry) {
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Path != entries[j].Path {
			return entries[i].Path < entries[j].Path
		}
		if entries[i].Line != entries[j].Line {
			return entries[i].Line < entries[j].Line
		}
		return entries[i].Text < entries[j].Text
	})
}

func isIndexablePath(pathValue string, idxExts map[string]struct{}) bool {
	ext := normalizeExtToken(path.Ext(pathValue))
	_, ok := idxExts[ext]
	return ok
}

func normalizeExtToken(ext string) string {
	trimmed := strings.TrimSpace(ext)
	if trimmed == "" {
		return ""
	}
	trimmed = strings.TrimPrefix(trimmed, ".")
	return strings.ToLower(trimmed)
}

func normalizePathPrefix(prefix string) string {
	trimmed := strings.TrimSpace(prefix)
	trimmed = strings.ReplaceAll(trimmed, "\\", "/")
	trimmed = strings.TrimPrefix(trimmed, "./")
	trimmed = strings.TrimPrefix(trimmed, "/")
	trimmed = strings.TrimSuffix(trimmed, "/")
	return trimmed
}

func filterEntriesByPath(entries []qEntry, prefix string) []qEntry {
	if prefix == "" || len(entries) == 0 {
		return entries
	}
	out := make([]qEntry, 0, len(entries))
	for _, entry := range entries {
		normalized := strings.ReplaceAll(entry.Path, "\\", "/")
		if normalized == prefix || strings.HasPrefix(normalized, prefix+"/") {
			out = append(out, entry)
		}
	}
	return out
}

func normalizeSpace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func baseCodeLine(line string) string {
	if idx := strings.IndexByte(line, '\n'); idx >= 0 {
		line = line[:idx]
	}
	return strings.TrimLeft(line, " \t")
}

func grepPhraseMatch(query string, text string) bool {
	queries := splitOrQueries(query)
	if len(queries) == 0 {
		return false
	}
	t := strings.ToLower(text)
	for _, term := range queries {
		q := strings.TrimSpace(strings.ToLower(term))
		if q == "" {
			continue
		}
		if strings.Contains(t, q) {
			return true
		}
	}
	return false
}

func filterGrepEntries(query string, entries []qEntry) []qEntry {
	if strings.TrimSpace(query) == "" {
		return nil
	}
	out := make([]qEntry, 0, len(entries))
	for _, entry := range entries {
		if grepPhraseMatch(query, entry.Text) {
			out = append(out, entry)
		}
	}
	return out
}

func filterIdxEntries(query string, entries []qEntry) []qEntry {
	terms := identifierTerms(query)
	if len(terms) == 0 {
		return entries
	}
	out := make([]qEntry, 0, len(entries))
	for _, entry := range entries {
		text := strings.ToLower(entry.Text)
		for _, term := range terms {
			if strings.Contains(text, term) {
				out = append(out, entry)
				break
			}
		}
	}
	return out
}

func identifierTerms(query string) []string {
	queries := splitOrQueries(query)
	if len(queries) == 0 {
		return nil
	}
	out := make([]string, 0, len(queries))
	for _, term := range queries {
		if !isIdentifierQuery(term) {
			return nil
		}
		out = append(out, strings.ToLower(strings.TrimSpace(term)))
	}
	return out
}

func splitOrQueries(query string) []string {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil
	}
	if !strings.Contains(trimmed, "|") {
		return []string{trimmed}
	}
	parts := strings.Split(trimmed, "|")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

func matchRankSingle(query string, text string) int {
	query = strings.TrimSpace(query)
	if query == "" {
		return matchLow
	}
	normalizedText := normalizeSpace(strings.ToLower(text))
	normalizedQuery := normalizeSpace(strings.ToLower(query))
	if normalizedQuery != "" && strings.Contains(normalizedText, normalizedQuery) {
		return matchHigh
	}
	tokens := strings.Fields(normalizedQuery)
	if len(tokens) < 2 {
		return matchLow
	}
	pos := 0
	for _, tok := range tokens {
		idx := strings.Index(normalizedText[pos:], tok)
		if idx < 0 {
			return matchLow
		}
		pos += idx + len(tok)
	}
	return matchMid
}

func appendEntriesFromResults(entries []qEntry, seen map[string]struct{}, results []search.Result) []qEntry {
	for _, r := range results {
		if len(r.MatchLines) > 0 && len(r.MatchLines) == len(r.MatchTexts) {
			for i, line := range r.MatchLines {
				entry := qEntry{
					Path: r.Path,
					Line: line,
					Text: baseCodeLine(r.MatchTexts[i]),
				}
				key := entryKey(entry.Path, entry.Line)
				if _, ok := seen[key]; ok {
					continue
				}
				seen[key] = struct{}{}
				entries = append(entries, entry)
			}
			continue
		}
		line := r.MatchLine
		if line == 0 {
			line = r.StartLine
		}
		entry := qEntry{
			Path: r.Path,
			Line: line,
			Text: baseCodeLine(r.Snippet),
		}
		key := entryKey(entry.Path, entry.Line)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		entries = append(entries, entry)
	}
	return entries
}

func isIdentifierQuery(query string) bool {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return false
	}
	return !strings.ContainsAny(trimmed, " \t")
}

func lineMatchesTerms(line string, terms []string, wordsOnly bool, matchCase bool) bool {
	if len(terms) == 0 {
		return false
	}
	target := line
	if !matchCase {
		target = strings.ToLower(line)
	}
	for _, term := range terms {
		if term == "" {
			continue
		}
		checkTerm := term
		if !matchCase {
			checkTerm = strings.ToLower(term)
		}
		if wordsOnly {
			if !containsWord(target, checkTerm) {
				return false
			}
			continue
		}
		if !strings.Contains(target, checkTerm) {
			return false
		}
	}
	return true
}

func containsWord(line string, term string) bool {
	if term == "" {
		return false
	}
	start := 0
	for {
		idx := strings.Index(line[start:], term)
		if idx < 0 {
			return false
		}
		idx += start
		end := idx + len(term)
		if isIdentifierBoundary(line, idx, end) {
			return true
		}
		start = end
	}
}

func isIdentifierBoundary(line string, start, end int) bool {
	if start > 0 && isIdentifierChar(line[start-1]) {
		return false
	}
	if end < len(line) && isIdentifierChar(line[end]) {
		return false
	}
	return true
}

func isIdentifierChar(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z':
		return true
	case b >= 'A' && b <= 'Z':
		return true
	case b >= '0' && b <= '9':
		return true
	case b == '_':
		return true
	default:
		return false
	}
}

func entryKey(path string, line uint32) string {
	var b strings.Builder
	b.Grow(len(path) + 16)
	b.WriteString(path)
	b.WriteString("#")
	b.WriteString(strconv.FormatUint(uint64(line), 10))
	return b.String()
}

func extSetToSuffixes(exts map[string]struct{}) []string {
	if len(exts) == 0 {
		return nil
	}
	out := make([]string, 0, len(exts))
	for ext := range exts {
		if ext == "" {
			continue
		}
		out = append(out, "."+ext)
	}
	sort.Strings(out)
	return out
}

func setKeys(values map[string]struct{}) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func maxScanLineSize(maxFileSize int64) int {
	const defaultMax = 1024 * 1024
	const minMax = 64 * 1024
	if maxFileSize <= 0 {
		return defaultMax
	}
	if maxFileSize > int64(defaultMax) {
		return defaultMax
	}
	if maxFileSize < int64(minMax) {
		return minMax
	}
	return int(maxFileSize)
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}
