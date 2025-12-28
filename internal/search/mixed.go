package search

import (
	"bufio"
	"io"
	"os"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/profile"
	"github.com/memkit/repodex/internal/scan"
	"github.com/memkit/repodex/internal/store"
	"github.com/memkit/repodex/internal/tokenize"
)

// SearchReport includes results plus metadata for repodex q output.
type SearchReport struct {
	Results   []Result
	TotalHits int
	Backend   string
}

const (
	backendIndex = "index"
	backendScan  = "scan"
	backendMixed = "mixed"
)

// SearchMixed runs indexed search and optional on-demand scan for missing extensions.
func SearchMixed(root string, q string, opts Options) (SearchReport, error) {
	cfg, rules, err := loadSearchConfig(root)
	if err != nil {
		return SearchReport{}, err
	}
	if opts.ExtFilter != nil {
		opts.AllowedExts = allowedExtsFromSpec(rules.IncludeExt, *opts.ExtFilter)
	}

	indexedExts := indexedExtSet(rules.IncludeExt)
	onlyMode := opts.ExtFilter != nil && len(opts.ExtFilter.Only) > 0

	var effectiveExts map[string]struct{}
	if opts.ExtFilter != nil {
		effectiveExts = opts.AllowedExts
	}

	indexedAllowed := effectiveExts
	if indexedAllowed != nil {
		indexedAllowed = intersectExts(indexedAllowed, indexedExts)
	}
	missingExts := missingExts(effectiveExts, indexedExts)

	runIndex := true
	runScan := false
	if opts.ExtFilter != nil {
		runIndex = len(indexedAllowed) > 0
		runScan = len(missingExts) > 0
		if onlyMode && len(indexedAllowed) == 0 {
			runIndex = false
		}
		if onlyMode && len(missingExts) == 0 {
			runScan = false
		}
	}

	report := SearchReport{Backend: backendLabel(runIndex, runScan)}
	if !runIndex && !runScan {
		return report, nil
	}

	topK := normalizeTopK(opts.TopK)
	var results []Result
	totalHits := 0

	if runIndex {
		chunks, err := index.LoadChunkEntries(store.ChunksPath(root))
		if err != nil {
			return SearchReport{}, err
		}
		terms, _, err := index.LoadTerms(store.TermsPath(root))
		if err != nil {
			return SearchReport{}, err
		}
		postings, err := index.LoadPostings(store.PostingsPath(root))
		if err != nil {
			return SearchReport{}, err
		}
		indexOpts := opts
		indexOpts.AllowedExts = indexedAllowed
		indexResults, indexTotal, err := SearchWithIndexSummary(root, cfg, chunks, nil, terms, postings, q, indexOpts)
		if err != nil {
			return SearchReport{}, err
		}
		results = append(results, indexResults...)
		totalHits += indexTotal
	}

	if runScan {
		scanResults, scanTotal, err := scanSearchMissingExts(root, cfg, rules, q, opts, missingExts)
		if err != nil {
			return SearchReport{}, err
		}
		results = append(results, scanResults...)
		totalHits += scanTotal
	}

	if topK > 0 && len(results) > topK {
		results = results[:topK]
	}
	report.Results = results
	report.TotalHits = totalHits
	return report, nil
}

func loadSearchConfig(root string) (config.Config, profile.EffectiveRules, error) {
	userCfg, _, err := config.LoadUserConfig(store.ConfigPath(root))
	if err != nil {
		return config.Config{}, profile.EffectiveRules{}, err
	}
	cfg, profiles, err := config.ApplyOverrides(config.DefaultRuntimeConfig(), userCfg)
	if err != nil {
		return config.Config{}, profile.EffectiveRules{}, err
	}
	rules, err := profile.BuildEffectiveRules(root, profiles, cfg)
	if err != nil {
		return config.Config{}, profile.EffectiveRules{}, err
	}
	cfg = profile.ApplyRules(cfg, rules)
	return cfg, rules, nil
}

func indexedExtSet(exts []string) map[string]struct{} {
	out := make(map[string]struct{}, len(exts))
	for _, ext := range exts {
		normalized := normalizeExtToken(ext)
		if normalized == "" {
			continue
		}
		out[normalized] = struct{}{}
	}
	return out
}

func missingExts(effective map[string]struct{}, indexed map[string]struct{}) map[string]struct{} {
	if effective == nil {
		return nil
	}
	out := make(map[string]struct{})
	for ext := range effective {
		if _, ok := indexed[ext]; ok {
			continue
		}
		out[ext] = struct{}{}
	}
	return out
}

func intersectExts(left map[string]struct{}, right map[string]struct{}) map[string]struct{} {
	if left == nil || right == nil {
		return nil
	}
	out := make(map[string]struct{})
	for ext := range left {
		if _, ok := right[ext]; ok {
			out[ext] = struct{}{}
		}
	}
	return out
}

func backendLabel(runIndex bool, runScan bool) string {
	switch {
	case runIndex && runScan:
		return backendMixed
	case runScan:
		return backendScan
	default:
		return backendIndex
	}
}

func scanSearchMissingExts(root string, cfg config.Config, rules profile.EffectiveRules, q string, opts Options, missing map[string]struct{}) ([]Result, int, error) {
	if len(missing) == 0 {
		return nil, 0, nil
	}
	terms := scanQueryTerms(q, cfg.Token, opts.MatchCase)
	if len(terms) == 0 {
		return nil, 0, nil
	}

	exts := make([]string, 0, len(missing))
	for ext := range missing {
		exts = append(exts, "."+ext)
	}
	sort.Strings(exts)

	refs, err := scan.WalkRefsWithExts(root, rules, exts)
	if err != nil {
		return nil, 0, err
	}

	var results []Result
	totalHits := 0
	for _, ref := range refs {
		file, err := os.Open(ref.AbsPath)
		if err != nil {
			return nil, 0, err
		}
		scanner := bufio.NewScanner(file)
		bufSize := maxScanLineSize(rules.ScanSettings.MaxTextFileSizeBytes)
		scanner.Buffer(make([]byte, 0, 64*1024), bufSize)
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := strings.TrimRight(scanner.Text(), "\r")
			if !lineMatchesTerms(line, terms, opts.WordsOnly, opts.MatchCase) {
				continue
			}
			totalHits++
			results = append(results, Result{
				Path:      ref.RelPath,
				StartLine: uint32(lineNum),
				EndLine:   uint32(lineNum),
				MatchLine: uint32(lineNum),
				Snippet:   line,
			})
		}
		if err := scanner.Err(); err != nil && err != io.EOF {
			_ = file.Close()
			return nil, 0, err
		}
		if err := file.Close(); err != nil {
			return nil, 0, err
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Path == results[j].Path {
			return results[i].MatchLine < results[j].MatchLine
		}
		return results[i].Path < results[j].Path
	})
	return results, totalHits, nil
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

func scanQueryTerms(q string, tokenCfg config.TokenizationConfig, matchCase bool) []string {
	if !matchCase {
		return tokenize.New(tokenCfg).Text(q)
	}
	raw := scanRawTerms(q)
	return normalizeRawTerms(raw, tokenCfg)
}

func scanRawTerms(text string) []string {
	var tokens []string
	var buf []rune
	flush := func() {
		if len(buf) > 0 {
			tokens = append(tokens, string(buf))
			buf = buf[:0]
		}
	}
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			buf = append(buf, r)
			continue
		}
		flush()
	}
	flush()
	return expandRawTokens(tokens)
}

func expandRawTokens(tokens []string) []string {
	var expanded []string
	for _, tok := range tokens {
		parts := splitIdentifierRaw(tok)
		expanded = append(expanded, parts...)
	}
	return expanded
}

func splitIdentifierRaw(tok string) []string {
	runes := []rune(tok)
	if len(runes) == 0 {
		return nil
	}
	var parts []string
	start := 0
	for i := 1; i < len(runes); i++ {
		prev := runes[i-1]
		curr := runes[i]
		nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])

		switch {
		case unicode.IsDigit(prev) != unicode.IsDigit(curr):
			parts = append(parts, string(runes[start:i]))
			start = i
		case unicode.IsLower(prev) && unicode.IsUpper(curr):
			parts = append(parts, string(runes[start:i]))
			start = i
		case unicode.IsUpper(prev) && unicode.IsUpper(curr) && nextLower:
			parts = append(parts, string(runes[start:i]))
			start = i
		}
	}
	if start < len(runes) {
		parts = append(parts, string(runes[start:]))
	}
	return parts
}

func normalizeRawTerms(tokens []string, cfg config.TokenizationConfig) []string {
	stopWords := make(map[string]struct{}, len(cfg.StopWords))
	for _, w := range cfg.StopWords {
		stopWords[strings.ToLower(w)] = struct{}{}
	}
	allowShort := make(map[string]struct{}, len(cfg.AllowShortTokens))
	for _, w := range cfg.AllowShortTokens {
		allowShort[strings.ToLower(w)] = struct{}{}
	}

	unique := make(map[string]struct{}, len(tokens))
	for _, tok := range tokens {
		lower := strings.ToLower(tok)
		if lower == "" {
			continue
		}
		if _, ok := stopWords[lower]; ok {
			continue
		}
		length := utf8.RuneCountInString(lower)
		if length > cfg.MaxTokenLen {
			continue
		}
		if length < cfg.MinTokenLen {
			if _, ok := allowShort[lower]; !ok {
				continue
			}
		}
		if isNumericRaw(lower) {
			continue
		}
		if cfg.DropHexLen > 0 && length >= cfg.DropHexLen && isHexRaw(lower) {
			continue
		}
		unique[tok] = struct{}{}
	}
	out := make([]string, 0, len(unique))
	for tok := range unique {
		out = append(out, tok)
	}
	sort.Strings(out)
	return out
}

func isNumericRaw(tok string) bool {
	if tok == "" {
		return false
	}
	for _, r := range tok {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func isHexRaw(tok string) bool {
	if tok == "" {
		return false
	}
	for _, r := range tok {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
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

func isIdentifierBoundary(line string, start int, end int) bool {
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
