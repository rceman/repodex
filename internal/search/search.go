package search

import (
	"fmt"
	"math"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
	"github.com/memkit/repodex/internal/textutil"
	"github.com/memkit/repodex/internal/tokenize"
)

// Options controls search behavior.
type Options struct {
	TopK        int
	MaxPerFile  int
	Scope       bool
	FilterKind  string
	WordsOnly   bool
	MatchCase   bool
	ExtFilter   *ExtFilterSpec
	AllowedExts map[string]struct{}
}

func normalizeTopK(topK int) int {
	if topK < 0 {
		return topK
	}
	if topK == 0 {
		return 20
	}
	if topK > 20 {
		return 20
	}
	return topK
}

func candidatePoolSize(topK int) int {
	size := topK * 10
	if size < 50 {
		return 50
	}
	return size
}

// Result represents a ranked chunk.
type Result struct {
	ChunkID        uint32   `json:"chunk_id"`
	Path           string   `json:"path"`
	StartLine      uint32   `json:"start_line"`
	EndLine        uint32   `json:"end_line"`
	MatchLine      uint32   `json:"match_line,omitempty"`
	MatchLines     []uint32 `json:"match_lines,omitempty"`
	MatchTexts     []string `json:"match_texts,omitempty"`
	ScopeStartLine uint32   `json:"scope_start_line,omitempty"`
	ScopeEndLine   uint32   `json:"scope_end_line,omitempty"`
	ScopeKind      string   `json:"scope_kind,omitempty"`
	ScopeName      string   `json:"scope_name,omitempty"`
	Score          float64  `json:"score"`
	Snippet        string   `json:"snippet"`
	Why            []string `json:"why"`
}

// Search executes a keyword search over the serialized index.
func Search(root string, q string, opts Options) ([]Result, error) {
	topK := opts.TopK
	unlimited := topK < 0
	if !unlimited {
		topK = normalizeTopK(topK)
	}
	maxPerFile := opts.MaxPerFile
	if maxPerFile <= 0 {
		maxPerFile = 2
	}

	cfg, rules, err := loadSearchConfig(root)
	if err != nil {
		return nil, err
	}
	if opts.ExtFilter != nil {
		opts.AllowedExts = allowedExtsFromSpec(rules.IncludeExt, *opts.ExtFilter)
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

	return SearchWithIndex(root, cfg, chunks, nil, terms, postings, q, Options{
		TopK:        topK,
		MaxPerFile:  maxPerFile,
		Scope:       opts.Scope,
		FilterKind:  opts.FilterKind,
		WordsOnly:   opts.WordsOnly,
		MatchCase:   opts.MatchCase,
		AllowedExts: opts.AllowedExts,
	})
}

// SearchWithIndex executes a keyword search using provided index data.
func SearchWithIndex(root string, cfg config.Config, chunks []index.ChunkEntry, chunkMap map[uint32]index.ChunkEntry, terms map[string]index.TermInfo, postings []uint32, q string, opts Options) ([]Result, error) {
	results, _, err := SearchWithIndexSummary(root, cfg, chunks, chunkMap, terms, postings, q, opts)
	return results, err
}

// SearchWithIndexSummary executes a keyword search and reports total hits before top_k.
func SearchWithIndexSummary(root string, cfg config.Config, chunks []index.ChunkEntry, chunkMap map[uint32]index.ChunkEntry, terms map[string]index.TermInfo, postings []uint32, q string, opts Options) ([]Result, int, error) {
	topK := opts.TopK
	unlimited := topK < 0
	if !unlimited {
		topK = normalizeTopK(topK)
	}
	maxPerFile := opts.MaxPerFile
	if maxPerFile <= 0 {
		maxPerFile = 2
	}

	tok := tokenize.New(cfg.Token)
	tokens := scanQueryTerms(q, cfg.Token, false)
	uniqueTerms := make([]string, 0, len(tokens))
	seen := make(map[string]struct{})
	for _, tok := range tokens {
		if _, ok := seen[tok]; ok {
			continue
		}
		seen[tok] = struct{}{}
		uniqueTerms = append(uniqueTerms, tok)
	}

	if len(uniqueTerms) == 0 || len(chunks) == 0 {
		return nil, 0, nil
	}

	if chunkMap == nil {
		chunkMap = make(map[uint32]index.ChunkEntry, len(chunks))
		for _, ch := range chunks {
			chunkMap[ch.ChunkID] = ch
		}
	}

	var allowedChunks map[uint32]struct{}
	if opts.AllowedExts != nil {
		allowedChunks = make(map[uint32]struct{}, len(chunks))
		for _, ch := range chunks {
			ext := normalizeExtToken(path.Ext(ch.Path))
			if _, ok := opts.AllowedExts[ext]; ok {
				allowedChunks[ch.ChunkID] = struct{}{}
			}
		}
		if len(allowedChunks) == 0 {
			return nil, 0, nil
		}
	}

	N := float64(len(chunks))
	if allowedChunks != nil {
		N = float64(len(allowedChunks))
	}
	scores := make(map[uint32]float64)
	why := make(map[uint32][]string)

	for _, term := range uniqueTerms {
		info, ok := terms[term]
		if !ok {
			continue
		}
		if info.DF == 0 {
			continue
		}
		idf := math.Log(1 + N/float64(info.DF))
		start := info.Offset / 4
		end := start + uint64(info.DF)
		if end > uint64(len(postings)) {
			return nil, 0, fmt.Errorf("postings out of range for term %s", term)
		}
		for _, chunkID := range postings[start:end] {
			if allowedChunks != nil {
				if _, ok := allowedChunks[chunkID]; !ok {
					continue
				}
			}
			scores[chunkID] += idf
			why[chunkID] = append(why[chunkID], term)
		}
	}

	results := make([]Result, 0, len(scores))
	for id, score := range scores {
		ch, ok := chunkMap[id]
		if !ok {
			return nil, 0, fmt.Errorf("missing chunk %d", id)
		}
		results = append(results, Result{
			ChunkID:   id,
			Path:      ch.Path,
			StartLine: ch.StartLine,
			EndLine:   ch.EndLine,
			Score:     score,
			Snippet:   ch.Snippet,
			Why:       why[id],
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].ChunkID < results[j].ChunkID
		}
		return results[i].Score > results[j].Score
	})

	if root != "" {
		candidateK := topK
		if unlimited {
			candidateK = len(results)
		} else if opts.FilterKind == "dec" || opts.FilterKind == "use" || opts.WordsOnly {
			candidateK = candidatePoolSize(topK)
		}
		rerankTop(root, tok, results, uniqueTerms, maxPerFile, candidateK)
	}

	candidateK := topK
	if unlimited {
		candidateK = len(results)
	} else if opts.FilterKind == "dec" || opts.FilterKind == "use" || opts.WordsOnly {
		candidateK = candidatePoolSize(topK)
	}

	filtered := make([]Result, 0, len(results))
	perFileCount := make(map[string]int)
	for _, r := range results {
		if perFileCount[r.Path] >= maxPerFile {
			continue
		}
		perFileCount[r.Path]++
		filtered = append(filtered, r)
		if len(filtered) >= candidateK {
			break
		}
	}

	didEnrich := false
	if root != "" && (opts.FilterKind == "dec" || opts.FilterKind == "use" || opts.WordsOnly || opts.MatchCase) {
		enrichSnippets(root, tok, filtered, uniqueTerms, cfg.Limits.MaxSnippetBytes)
		didEnrich = true
	}

	filtered = applyGoFilters(root, filtered, q, opts)
	totalHits := len(filtered)
	if !unlimited && len(filtered) > topK && !opts.Scope {
		filtered = filtered[:topK]
	}

	if root != "" && !didEnrich {
		enrichSnippets(root, tok, filtered, uniqueTerms, cfg.Limits.MaxSnippetBytes)
	}
	if root != "" && opts.Scope {
		enrichScopes(root, filtered)
	}

	return filtered, totalHits, nil
}

func enrichSnippets(root string, tok tokenize.Tokenizer, results []Result, terms []string, maxBytes int) {
	if len(results) == 0 {
		return
	}
	lineCache := make(map[string][]string)
	for i := range results {
		r := &results[i]
		if len(terms) == 0 {
			continue
		}
		lines, ok := lineCache[r.Path]
		if !ok {
			abs := filepath.Join(root, filepath.FromSlash(r.Path))
			data, err := os.ReadFile(abs)
			if err != nil {
				lineCache[r.Path] = nil
				continue
			}
			normalized := textutil.NormalizeNewlinesBytes(data)
			lines = strings.Split(string(normalized), "\n")
			lineCache[r.Path] = lines
		}
		if lines == nil {
			continue
		}
		if r.MatchLine == 0 {
			r.MatchLine = findBestMatchLine(lines, int(r.StartLine), int(r.EndLine), terms, tok)
		}
		matchLines, matchTexts := collectMatchingLines(lines, int(r.StartLine), int(r.EndLine), terms, tok)
		if len(matchLines) > 0 {
			r.MatchLines = matchLines
			r.MatchTexts = matchTexts
		}
		snippet := extractTermSnippet(lines, int(r.StartLine), int(r.EndLine), terms, maxBytes, tok)
		if snippet != "" {
			r.Snippet = snippet
		}
	}
}

func findBestMatchLine(lines []string, start, end int, terms []string, tok tokenize.Tokenizer) uint32 {
	if start < 1 {
		start = 1
	}
	if end > len(lines) {
		end = len(lines)
	}
	if start > end {
		return 0
	}
	termSet := make(map[string]struct{}, len(terms))
	for _, t := range terms {
		trimmed := strings.TrimSpace(t)
		if trimmed == "" {
			continue
		}
		termSet[trimmed] = struct{}{}
	}
	if len(termSet) == 0 {
		return 0
	}

	bestLine := 0
	bestCoverage := 0
	for i := start - 1; i < end; i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		ltoks := tok.Text(line)
		if len(ltoks) == 0 {
			continue
		}
		lineSeen := make(map[string]struct{}, len(termSet))
		lineCov := 0
		for _, w := range ltoks {
			if _, ok := termSet[w]; !ok {
				continue
			}
			if _, ok := lineSeen[w]; ok {
				continue
			}
			lineSeen[w] = struct{}{}
			lineCov++
		}
		if lineCov > bestCoverage {
			bestCoverage = lineCov
			bestLine = i + 1
		}
	}
	return uint32(bestLine)
}

func extractTermSnippet(lines []string, start, end int, terms []string, maxBytes int, tok tokenize.Tokenizer) string {
	cands := collectMatchCandidates(lines, start, end, terms, tok)
	if len(cands) == 0 {
		return ""
	}

	bestCov := 0
	bestIdx := -1
	for _, c := range cands {
		if c.cov > bestCov || (c.cov == bestCov && (bestIdx == -1 || c.idx < bestIdx)) {
			bestCov = c.cov
			bestIdx = c.idx
		}
	}

	selected := make([]int, 0, 3)
	if bestIdx >= 0 && bestCov == cands[0].terms {
		selected = append(selected, bestIdx)
	} else {
		sort.Slice(cands, func(i, j int) bool {
			if cands[i].cov != cands[j].cov {
				return cands[i].cov > cands[j].cov
			}
			return cands[i].idx < cands[j].idx
		})
		seen := make(map[int]struct{}, 3)
		for _, c := range cands {
			if len(selected) >= 3 {
				break
			}
			if _, ok := seen[c.idx]; ok {
				continue
			}
			seen[c.idx] = struct{}{}
			selected = append(selected, c.idx)
		}
	}

	var b strings.Builder
	for k, idx := range selected {
		if k > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(lines[idx])
	}

	snippet := b.String()
	if maxBytes > 0 {
		raw := []byte(snippet)
		if len(raw) > maxBytes {
			raw = raw[:maxBytes]
			for len(raw) > 0 && !utf8.Valid(raw) {
				raw = raw[:len(raw)-1]
			}
			snippet = strings.TrimRight(string(raw), "\n")
		}
	}
	return snippet
}

type lineCandidate struct {
	idx    int
	cov    int
	maxCov int
	terms  int
}

func collectMatchCandidates(lines []string, start, end int, terms []string, tok tokenize.Tokenizer) []lineCandidate {
	if start < 1 {
		start = 1
	}
	if end > len(lines) {
		end = len(lines)
	}
	if start > end {
		return nil
	}

	termSet := make(map[string]struct{}, len(terms))
	for _, t := range terms {
		trimmed := strings.TrimSpace(t)
		if trimmed == "" {
			continue
		}
		termSet[trimmed] = struct{}{}
	}
	if len(termSet) == 0 {
		return nil
	}

	cands := make([]lineCandidate, 0, 8)
	maxCov := 0
	termCount := len(termSet)

	for i := start - 1; i < end; i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		ltoks := tok.Text(line)
		if len(ltoks) == 0 {
			continue
		}
		lineSeen := make(map[string]struct{}, len(termSet))
		cov := 0
		for _, w := range ltoks {
			if _, ok := termSet[w]; !ok {
				continue
			}
			if _, ok := lineSeen[w]; ok {
				continue
			}
			lineSeen[w] = struct{}{}
			cov++
		}
		if cov == 0 {
			continue
		}
		if cov > maxCov {
			maxCov = cov
		}
		cands = append(cands, lineCandidate{idx: i, cov: cov, terms: termCount})
	}
	if maxCov > 0 {
		for i := range cands {
			cands[i].maxCov = maxCov
		}
	}
	return cands
}

func collectMatchingLines(lines []string, start, end int, terms []string, tok tokenize.Tokenizer) ([]uint32, []string) {
	cands := collectMatchCandidates(lines, start, end, terms, tok)
	if len(cands) == 0 {
		return nil, nil
	}
	matchLines := make([]uint32, 0, len(cands))
	matchTexts := make([]string, 0, len(cands))
	for _, c := range cands {
		matchLines = append(matchLines, uint32(c.idx+1))
		matchTexts = append(matchTexts, lines[c.idx])
	}
	return matchLines, matchTexts
}

type rerankInfo struct {
	bestLineCoverage int
	chunkCoverage    int
	spanLines        int
	isTest           bool
}

func rerankTop(root string, tok tokenize.Tokenizer, results []Result, terms []string, maxPerFile, topK int) {
	if len(results) < 2 || len(terms) == 0 {
		return
	}
	termSet := make(map[string]struct{}, len(terms))
	for _, t := range terms {
		trimmed := strings.TrimSpace(t)
		if trimmed == "" {
			continue
		}
		termSet[trimmed] = struct{}{}
	}
	if len(termSet) == 0 {
		return
	}

	limit := topK * maxPerFile * 50
	if limit <= 0 || limit > len(results) {
		limit = len(results)
	}

	lineCache := make(map[string][]string)
	infoByID := make(map[uint32]rerankInfo, limit)

	for i := 0; i < limit; i++ {
		r := results[i]
		info := rerankInfo{
			spanLines: int(r.EndLine - r.StartLine + 1),
			isTest:    strings.HasSuffix(r.Path, "_test.go"),
		}
		lines, ok := lineCache[r.Path]
		if !ok {
			abs := filepath.Join(root, filepath.FromSlash(r.Path))
			data, err := os.ReadFile(abs)
			if err != nil {
				lineCache[r.Path] = nil
				infoByID[r.ChunkID] = info
				continue
			}
			normalized := textutil.NormalizeNewlinesBytes(data)
			lines = strings.Split(string(normalized), "\n")
			lineCache[r.Path] = lines
		}
		if lines != nil {
			bestLine, chunkCov := computeChunkMatchStats(lines, int(r.StartLine), int(r.EndLine), termSet, tok)
			info.bestLineCoverage = bestLine
			info.chunkCoverage = chunkCov
		}
		infoByID[r.ChunkID] = info
	}

	sort.SliceStable(results[:limit], func(i, j int) bool {
		ri := infoByID[results[i].ChunkID]
		rj := infoByID[results[j].ChunkID]
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		if ri.bestLineCoverage != rj.bestLineCoverage {
			return ri.bestLineCoverage > rj.bestLineCoverage
		}
		if ri.chunkCoverage != rj.chunkCoverage {
			return ri.chunkCoverage > rj.chunkCoverage
		}
		if ri.isTest != rj.isTest {
			return !ri.isTest
		}
		if ri.spanLines != rj.spanLines {
			return ri.spanLines < rj.spanLines
		}
		return results[i].ChunkID < results[j].ChunkID
	})
}

func computeChunkMatchStats(lines []string, start, end int, termSet map[string]struct{}, tok tokenize.Tokenizer) (int, int) {
	if start < 1 {
		start = 1
	}
	if end > len(lines) {
		end = len(lines)
	}
	if start > end || len(termSet) == 0 {
		return 0, 0
	}

	bestLine := 0
	chunkSeen := make(map[string]struct{}, len(termSet))

	for i := start - 1; i < end; i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			continue
		}
		ltoks := tok.Text(line)
		if len(ltoks) == 0 {
			continue
		}
		lineSeen := make(map[string]struct{}, len(termSet))
		lineCov := 0
		for _, w := range ltoks {
			if _, ok := termSet[w]; !ok {
				continue
			}
			if _, ok := lineSeen[w]; ok {
				continue
			}
			lineSeen[w] = struct{}{}
			lineCov++
			if _, ok := chunkSeen[w]; !ok {
				chunkSeen[w] = struct{}{}
			}
		}
		if lineCov > bestLine {
			bestLine = lineCov
		}
	}

	return bestLine, len(chunkSeen)
}

// RoundScores rounds result scores to two decimal places for display.
func RoundScores(results []Result) {
	for i := range results {
		results[i].Score = math.Round(results[i].Score*100) / 100
	}
}
