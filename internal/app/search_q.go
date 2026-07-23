package app

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/fetch"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/lang/factory"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/scan"
	"github.com/memkit/repodex/internal/search"
	"github.com/memkit/repodex/internal/store"
)

const (
	hitsPerGroup        = 6
	pageCap             = 12
	grepPageQuota       = 10
	idxPageQuota        = 2
	grepSnippetMaxBytes = 100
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

func runSearch(root string, q string, wordsOnly bool, grepOnly bool, matchCase bool, extFilter string, extFilterProvided bool, page int, qPaths []string, sections bool) error {
	q = normalizeSearchQuery(q)
	if q == "" {
		return fmt.Errorf("query cannot be empty")
	}
	if page < 1 {
		page = 1
	}
	if _, err := runPopularitySync(root); err != nil {
		return err
	}
	maintainHotStore(root)

	if !grepOnly {
		if err := runIndexSync(root); err != nil {
			return err
		}
	}
	cfg, profiles, rules, err := loadSearchState(root)
	if err != nil {
		return err
	}
	if len(profiles) == 0 {
		return fmt.Errorf("profiles are required in .repodex.json")
	}
	idxExts := indexableExtsForProfiles(profiles)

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

	var idxEntries []qEntry
	if !grepOnly {
		var err error
		idxEntries, err = indexEntries(root, q, cfg, wordsOnly, matchCase, allowedIdxExts)
		if err != nil {
			return err
		}
	}

	var grepAllowed map[string]struct{}
	if extFilterProvided {
		grepAllowed = allowedIdxExts
	}
	grepEntries, err := grepEntries(root, rules, q, grepAllowed, wordsOnly, matchCase, grepSnippetMaxBytes)
	if err != nil {
		return err
	}

	pathPrefixes := normalizePathPrefixes(root, qPaths)
	if len(pathPrefixes) > 0 {
		idxEntries = filterEntriesByPaths(idxEntries, pathPrefixes)
		grepEntries = filterEntriesByPaths(grepEntries, pathPrefixes)
	}

	lineCounter := func(relPath string) (int, error) {
		fullPath, err := fetch.ResolvePath(root, relPath)
		if err != nil {
			return 0, err
		}
		return countLines(fullPath)
	}
	scoreBoosts := searchScoreBoosts(root, idxEntries, grepEntries)
	out, err := renderQPage(q, page, idxEntries, grepEntries, idxExts, scoreBoosts, sections, lineCounter, wordsOnly, matchCase, cfg.LinesSeparator)
	if err != nil {
		return err
	}
	searchHotPath := ""
	if page == 1 {
		searchHotPath = firstRenderedSearchPath(out)
	}
	out, err = withTokensHeader(out)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprint(os.Stdout, out); err != nil {
		return err
	}
	if searchHotPath != "" {
		recordHotAccess(root, searchHotPath, hotEventSearch)
	}
	return nil
}

func normalizeSearchQuery(q string) string {
	if q == "" {
		return q
	}
	q = strings.ReplaceAll(q, `\(`, "(")
	q = strings.ReplaceAll(q, `\)`, ")")
	return q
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

func indexableExtsForProfiles(profileIDs []string) map[string]struct{} {
	extMap := factory.ExtensionMapForProfiles(profileIDs)
	out := make(map[string]struct{}, len(extMap))
	for ext := range extMap {
		normalized := normalizeExtToken(ext)
		if normalized != "" {
			out[normalized] = struct{}{}
		}
	}
	return out
}

// indexableExts is retained as a small compatibility helper for package-local
// callers and tests that need to inspect one profile's effective extensions.
func indexableExts(profileID string) map[string]struct{} {
	return indexableExtsForProfiles([]string{profileID})
}

func indexEntries(root string, q string, cfg config.Config, wordsOnly bool, matchCase bool, allowedExts map[string]struct{}) ([]qEntry, error) {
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

func grepEntries(root string, rules profile.EffectiveRules, q string, allowedExts map[string]struct{}, wordsOnly bool, matchCase bool, maxSnippetBytes int) ([]qEntry, error) {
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
			if !grepPhraseMatch(q, line, wordsOnly, matchCase) {
				continue
			}
			entries = append(entries, qEntry{
				Path: ref.RelPath,
				Line: uint32(lineNum),
				Text: baseCodeLine(grepLineSnippet(q, line, wordsOnly, matchCase, maxSnippetBytes)),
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

func renderQPage(query string, page int, idxEntries []qEntry, grepEntries []qEntry, idxExts map[string]struct{}, scoreBoosts map[string]float64, sections bool, lineCounter func(string) (int, error), wordsOnly bool, matchCase bool, sep string) (string, error) {
	if page < 1 {
		page = 1
	}
	filteredGrep := filterGrepEntries(query, grepEntries, wordsOnly, matchCase)
	filteredIdx := filterIdxEntries(query, idxEntries)
	dedupedIdx := dedupIdxEntries(filteredIdx, filteredGrep)
	orderedIdx := orderStream(query, dedupedIdx, idxExts, scoreBoosts)
	orderedGrep := orderStream(query, filteredGrep, idxExts, scoreBoosts)
	orderedIdx = preferOneHitPerFile(orderedIdx)
	orderedGrep = preferOneHitPerFile(orderedGrep)
	orderedIdx = clipIdxDisplayEntries(query, orderedIdx, wordsOnly, matchCase, grepSnippetMaxBytes)

	totalHits := len(orderedIdx) + len(orderedGrep)
	idxPage, grepPage, idxStart, idxEnd, grepStart, grepEnd, hasNext := pageStreams(orderedIdx, orderedGrep, page)

	var b strings.Builder
	_, _ = fmt.Fprintf(&b, ">hits=%d", totalHits)
	if hasNext {
		_, _ = fmt.Fprintf(&b, " next=page:%d", page+1)
	}
	_, _ = b.WriteString("\n")
	if len(grepPage) == 0 && len(idxPage) > 0 && len(orderedGrep) > 0 {
		_, _ = b.WriteString(">warning no exact matches left - showing only index results\n")
	}

	if sections {
		writeSectionHeader(&b, "idx", len(orderedIdx), idxStart, idxEnd)
		writeGroupedEntries(&b, idxPage, lineCounter, sep)

		writeSectionHeader(&b, "grep", len(orderedGrep), grepStart, grepEnd)
		writeGroupedEntries(&b, grepPage, lineCounter, sep)
	} else {
		writeGroupedEntries(&b, idxPage, lineCounter, sep)
		if len(idxPage) > 0 && len(grepPage) > 0 {
			_, _ = b.WriteString("~\n")
		}
		writeGroupedEntries(&b, grepPage, lineCounter, sep)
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

func writeGroupedEntries(b *strings.Builder, entries []qEntry, lineCounter func(string) (int, error), sep string) {
	lastPath := ""
	lineCounts := make(map[string]int)
	for _, entry := range entries {
		if entry.Path != lastPath {
			count := 0
			if lineCounter != nil {
				var ok bool
				count, ok = lineCounts[entry.Path]
				if !ok {
					value, err := lineCounter(entry.Path)
					if err == nil {
						count = value
					}
					lineCounts[entry.Path] = count
				}
			}
			_, _ = fmt.Fprintf(b, "-%s:%d\n", entry.Path, count)
			lastPath = entry.Path
		}
		_, _ = fmt.Fprintf(b, "%s\n", formatLineWithSeparator(int(entry.Line), collapseSearchDisplaySpaces(entry.Text), sep))
	}
}

func clipIdxDisplayEntries(query string, entries []qEntry, wordsOnly bool, matchCase bool, maxBytes int) []qEntry {
	if len(entries) == 0 {
		return entries
	}
	out := make([]qEntry, len(entries))
	copy(out, entries)
	for i := range out {
		out[i].Text = baseCodeLine(grepLineSnippet(query, out[i].Text, wordsOnly, matchCase, maxBytes))
	}
	return out
}

func collapseSearchDisplaySpaces(value string) string {
	if !strings.Contains(value, "    ") {
		return value
	}
	var b strings.Builder
	b.Grow(len(value))
	for i := 0; i < len(value); {
		if value[i] != ' ' {
			b.WriteByte(value[i])
			i++
			continue
		}
		j := i
		for j < len(value) && value[j] == ' ' {
			j++
		}
		run := j - i
		if run >= 4 {
			b.WriteString(" … ")
		} else {
			for k := 0; k < run; k++ {
				b.WriteByte(' ')
			}
		}
		i = j
	}
	return b.String()
}

func preferOneHitPerFile(entries []qEntry) []qEntry {
	if len(entries) <= 1 {
		return entries
	}
	seen := make(map[string]struct{}, len(entries))
	firstPass := make([]qEntry, 0, len(entries))
	rest := make([]qEntry, 0, len(entries))
	for _, e := range entries {
		if _, ok := seen[e.Path]; ok {
			rest = append(rest, e)
			continue
		}
		seen[e.Path] = struct{}{}
		firstPass = append(firstPass, e)
	}
	if len(rest) == 0 {
		return entries
	}
	out := make([]qEntry, 0, len(entries))
	out = append(out, firstPass...)
	out = append(out, rest...)
	return out
}

func firstRenderedSearchPath(out string) string {
	for _, line := range strings.Split(out, "\n") {
		if !strings.HasPrefix(line, "-") {
			continue
		}
		body := strings.TrimPrefix(line, "-")
		if body == "" {
			continue
		}
		// Search file headers are rendered as "-<path>:<line_count>".
		if i := strings.LastIndexByte(body, ':'); i > 0 {
			return body[:i]
		}
		return body
	}
	return ""
}

func pageStreams(idx []qEntry, grep []qEntry, page int) ([]qEntry, []qEntry, int, int, int, int, bool) {
	idxPos := 0
	grepPos := 0
	for p := 1; p <= page; p++ {
		idxRemaining := len(idx) - idxPos
		grepRemaining := len(grep) - grepPos
		idxTake := minInt(idxPageQuota, idxRemaining)
		grepTake := minInt(grepPageQuota, grepRemaining)
		slots := pageCap - (idxTake + grepTake)
		if slots > 0 {
			extra := minInt(slots, grepRemaining-grepTake)
			grepTake += extra
			slots -= extra
		}
		if slots > 0 {
			extra := minInt(slots, idxRemaining-idxTake)
			idxTake += extra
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

func orderStream(query string, entries []qEntry, idxExts map[string]struct{}, scoreBoosts map[string]float64) []qEntry {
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
		sortEntriesWithBoosts(b.high, scoreBoosts)
		sortEntriesWithBoosts(b.mid, scoreBoosts)
		sortEntriesWithBoosts(b.low, scoreBoosts)
		out = append(out, mixBuckets(b.high, b.mid, b.low)...)
	}
	return out
}

func entryRank(path string, idxExts map[string]struct{}) int {
	if isTestPath(path) {
		return 2
	}
	if isIndexablePath(path, idxExts) {
		return 1
	}
	return 3
}

func isTestPath(pathValue string) bool {
	normalized := strings.ToLower(filepath.ToSlash(pathValue))
	base := path.Base(normalized)

	if strings.Contains(normalized, "/tests/") ||
		strings.HasPrefix(normalized, "tests/") ||
		strings.Contains(normalized, "/__tests__/") ||
		strings.HasPrefix(normalized, "__tests__/") {
		return true
	}

	suffixes := []string{
		"_test.go",
		"_test.py",
		".test.ts",
		".test.tsx",
		".test.js",
		".test.jsx",
		".spec.ts",
		".spec.tsx",
		".spec.js",
		".spec.jsx",
		"_test.rs",
		"test.php",
	}
	for _, suffix := range suffixes {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}
	return strings.HasPrefix(base, "test_") && strings.HasSuffix(base, ".py")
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

func sortEntriesWithBoosts(entries []qEntry, boosts map[string]float64) {
	if len(boosts) == 0 {
		sortEntries(entries)
		return
	}
	sort.Slice(entries, func(i, j int) bool {
		bi := boosts[entries[i].Path]
		bj := boosts[entries[j].Path]
		if bi != bj {
			return bi > bj
		}
		if entries[i].Path != entries[j].Path {
			return entries[i].Path < entries[j].Path
		}
		if entries[i].Line != entries[j].Line {
			return entries[i].Line < entries[j].Line
		}
		return entries[i].Text < entries[j].Text
	})
}

func searchScoreBoosts(root string, idxEntries []qEntry, grepEntries []qEntry) map[string]float64 {
	_, hotData, err := loadHot(root)
	if err != nil {
		return nil
	}
	_, popData, err := loadPopularity(root)
	if err != nil {
		return nil
	}
	now := nowUnix()
	seen := make(map[string]struct{}, len(idxEntries)+len(grepEntries))
	boosts := make(map[string]float64, len(idxEntries)+len(grepEntries))
	for _, entry := range idxEntries {
		seen[entry.Path] = struct{}{}
	}
	for _, entry := range grepEntries {
		seen[entry.Path] = struct{}{}
	}
	for path := range seen {
		rec := hotData.Records[path]
		hotScore := decayHotScore(rec.Score, rec.UpdatedAtUnix, now)
		if hotScore < hotMinScore {
			hotScore = 0
		}
		popScore := float64(popData.Scores[path]) * hotPopWeight
		boost := hotScore + popScore
		if boost > 0 {
			boosts[path] = boost
		}
	}
	return boosts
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

func normalizePathPrefixes(root string, paths []string) []string {
	if len(paths) == 0 {
		return nil
	}
	dotPrefix := currentScopePrefix(root)
	out := make([]string, 0, len(paths))
	seen := make(map[string]struct{}, len(paths))
	for _, raw := range paths {
		normalized := normalizePathPrefix(raw)
		if normalized == "." {
			normalized = dotPrefix
		}
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	return out
}

func currentScopePrefix(root string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	rel, err := filepath.Rel(root, cwd)
	if err != nil {
		return ""
	}
	rel = filepath.ToSlash(rel)
	if rel == "." {
		return ""
	}
	return normalizePathPrefix(rel)
}

func filterEntriesByPath(entries []qEntry, prefix string) []qEntry {
	return filterEntriesByPaths(entries, []string{prefix})
}

func filterEntriesByPaths(entries []qEntry, prefixes []string) []qEntry {
	if len(prefixes) == 0 || len(entries) == 0 {
		return entries
	}
	out := make([]qEntry, 0, len(entries))
	for _, entry := range entries {
		normalized := strings.ReplaceAll(entry.Path, "\\", "/")
		for _, prefix := range prefixes {
			if normalized == prefix || strings.HasPrefix(normalized, prefix+"/") {
				out = append(out, entry)
				break
			}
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

func grepPhraseMatch(query string, text string, wordsOnly bool, matchCase bool) bool {
	queries := splitOrQueries(query)
	if len(queries) == 0 {
		return false
	}
	t := text
	if !matchCase {
		t = strings.ToLower(text)
	}
	for _, term := range queries {
		q, anchored := parseAnchoredTerm(strings.TrimSpace(term))
		if !matchCase {
			q = strings.ToLower(q)
		}
		if q == "" {
			continue
		}
		if wordsOnly {
			if anchored {
				start, _, ok := findIdentBounds(t, q)
				if ok && start == 0 {
					return true
				}
				continue
			}
			if containsIdent(t, q) {
				return true
			}
			continue
		}
		if anchored {
			if strings.HasPrefix(t, q) {
				return true
			}
			continue
		}
		if strings.Contains(t, q) {
			return true
		}
	}
	return false
}

func filterGrepEntries(query string, entries []qEntry, wordsOnly bool, matchCase bool) []qEntry {
	if strings.TrimSpace(query) == "" {
		return nil
	}
	out := make([]qEntry, 0, len(entries))
	for _, entry := range entries {
		if grepPhraseMatch(query, entry.Text, wordsOnly, matchCase) {
			out = append(out, entry)
		}
	}
	return out
}

func containsIdent(text string, term string) bool {
	if term == "" {
		return false
	}
	start := 0
	for {
		idx := strings.Index(text[start:], term)
		if idx < 0 {
			return false
		}
		pos := start + idx
		beforeOK := pos == 0 || !isIdentChar(text[pos-1])
		afterPos := pos + len(term)
		afterOK := afterPos >= len(text) || !isIdentChar(text[afterPos])
		if beforeOK && afterOK {
			return true
		}
		start = pos + 1
	}
}

func isIdentChar(b byte) bool {
	return (b >= 'a' && b <= 'z') ||
		(b >= 'A' && b <= 'Z') ||
		(b >= '0' && b <= '9') ||
		b == '_'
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
	out := make([]string, 0, 4)
	var b strings.Builder
	escaped := false
	for i := 0; i < len(trimmed); i++ {
		ch := trimmed[i]
		if escaped {
			b.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' {
			b.WriteByte(ch)
			escaped = true
			continue
		}
		if ch == '|' {
			item := strings.TrimSpace(b.String())
			if item != "" {
				out = append(out, item)
			}
			b.Reset()
			continue
		}
		b.WriteByte(ch)
	}
	item := strings.TrimSpace(b.String())
	if item != "" {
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

func withTokensHeader(out string) (string, error) {
	tokens, err := computeMapTokens(out)
	if err != nil {
		return "", err
	}
	i := strings.IndexByte(out, '\n')
	if i < 0 {
		return fmt.Sprintf("%s tokens%d\n", strings.TrimRight(out, "\n"), tokens), nil
	}
	return out[:i] + fmt.Sprintf(" tokens%d", tokens) + out[i:], nil
}

func trimSnippetBytes(value string, maxBytes int) string {
	if maxBytes <= 0 {
		return value
	}
	if len(value) <= maxBytes {
		return value
	}
	if maxBytes <= 3 {
		return strings.Repeat("…", maxBytes)
	}
	limit := maxBytes - 3
	cut := limit
	for cut > 0 && !utf8.ValidString(value[:cut]) {
		cut--
	}
	if cut == 0 {
		return "…"
	}
	return value[:cut] + "…"
}

func grepLineSnippet(query string, line string, wordsOnly bool, matchCase bool, maxBytes int) string {
	if maxBytes <= 0 || len(line) <= maxBytes {
		return line
	}
	start, end, ok := findFirstMatchBounds(query, line, wordsOnly, matchCase)
	if !ok {
		return trimSnippetBytes(line, maxBytes)
	}
	if start < 0 || end <= start || end > len(line) {
		return trimSnippetBytes(line, maxBytes)
	}
	prefixClipped := start > 0
	suffixClipped := end < len(line)
	budget := maxBytes
	if prefixClipped {
		budget -= 3
	}
	if suffixClipped {
		budget -= 3
	}
	if budget <= 0 {
		return trimSnippetBytes(line, maxBytes)
	}
	matchLen := end - start
	if matchLen >= budget {
		segment := trimSnippetBytes(line[start:end], budget)
		if prefixClipped {
			segment = "…" + segment
		}
		if suffixClipped {
			segment += "…"
		}
		return trimSnippetBytes(segment, maxBytes)
	}
	remain := budget - matchLen
	beforeWant := remain / 2
	afterWant := remain - beforeWant
	beforeAvail := start
	afterAvail := len(line) - end
	if beforeAvail < beforeWant {
		afterWant += beforeWant - beforeAvail
		beforeWant = beforeAvail
	}
	if afterAvail < afterWant {
		beforeWant += afterWant - afterAvail
		afterWant = afterAvail
	}
	if beforeWant > beforeAvail {
		beforeWant = beforeAvail
	}
	if afterWant > afterAvail {
		afterWant = afterAvail
	}
	beforeStart := alignStartToRune(line, start-beforeWant)
	afterEnd := alignEndToRune(line, end+afterWant)
	segment := line[beforeStart:start] + line[start:end] + line[end:afterEnd]
	if beforeStart > 0 {
		segment = "…" + segment
	}
	if afterEnd < len(line) {
		segment += "…"
	}
	return trimSnippetBytes(segment, maxBytes)
}

func findFirstMatchBounds(query string, text string, wordsOnly bool, matchCase bool) (int, int, bool) {
	terms := splitOrQueries(query)
	if len(terms) == 0 {
		return 0, 0, false
	}
	searchText := text
	if !matchCase {
		searchText = strings.ToLower(text)
	}
	for _, term := range terms {
		raw, anchored := parseAnchoredTerm(strings.TrimSpace(term))
		if raw == "" {
			continue
		}
		searchTerm := raw
		if !matchCase {
			searchTerm = strings.ToLower(raw)
		}
		if wordsOnly {
			start, end, ok := findIdentBounds(searchText, searchTerm)
			if ok && (!anchored || start == 0) {
				return start, end, true
			}
			continue
		}
		if anchored {
			if strings.HasPrefix(searchText, searchTerm) {
				return 0, len(searchTerm), true
			}
			continue
		}
		if idx := strings.Index(searchText, searchTerm); idx >= 0 {
			return idx, idx + len(searchTerm), true
		}
	}
	return 0, 0, false
}

func parseAnchoredTerm(term string) (string, bool) {
	anchored := false
	if strings.HasPrefix(term, "^") {
		anchored = true
		term = strings.TrimPrefix(term, "^")
	}
	return unescapeSearchTerm(term), anchored
}

func unescapeSearchTerm(term string) string {
	if !strings.Contains(term, "\\") {
		return term
	}
	var b strings.Builder
	for i := 0; i < len(term); i++ {
		ch := term[i]
		if ch == '\\' && i+1 < len(term) {
			next := term[i+1]
			if next == '|' || next == '^' || next == '\\' {
				b.WriteByte(next)
				i++
				continue
			}
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func findIdentBounds(text string, term string) (int, int, bool) {
	if term == "" {
		return 0, 0, false
	}
	start := 0
	for {
		idx := strings.Index(text[start:], term)
		if idx < 0 {
			return 0, 0, false
		}
		pos := start + idx
		beforeOK := pos == 0 || !isIdentChar(text[pos-1])
		afterPos := pos + len(term)
		afterOK := afterPos >= len(text) || !isIdentChar(text[afterPos])
		if beforeOK && afterOK {
			return pos, afterPos, true
		}
		start = pos + 1
	}
}

func alignStartToRune(value string, start int) int {
	if start <= 0 {
		return 0
	}
	if start >= len(value) {
		return len(value)
	}
	for start < len(value) && !utf8.RuneStart(value[start]) {
		start++
	}
	return start
}

func alignEndToRune(value string, end int) int {
	if end <= 0 {
		return 0
	}
	if end >= len(value) {
		return len(value)
	}
	for end > 0 && !utf8.RuneStart(value[end]) {
		end--
	}
	return end
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}
