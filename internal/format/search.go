package format

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/search"
)

// SearchOptions controls search output formatting.
type SearchOptions struct {
	TopK int
}

// WriteSearchCompact writes a compact search output without why grouping.
func WriteSearchCompact(w io.Writer, results []search.Result, opt SearchOptions) error {
	if len(results) == 0 {
		return nil
	}

	writer := bufio.NewWriter(w)

	lines, _ := summarizeSearchResults(results, opt)
	lastPath := ""
	for _, hit := range lines {
		if hit.Path != lastPath {
			if _, err := fmt.Fprintf(writer, "-%s\n", hit.Path); err != nil {
				return err
			}
			lastPath = hit.Path
		}

		line := hit.Line
		if line == 0 {
			line = hit.StartLine
		}
		codeLine := hit.CodeLine
		if _, err := fmt.Fprintf(writer, "%d: %s\n", line, codeLine); err != nil {
			return err
		}
	}

	return writer.Flush()
}

// SummarizeSearchResults returns the number of printed hit lines.
func SummarizeSearchResults(results []search.Result, opt SearchOptions) int {
	_, hits := summarizeSearchResults(results, opt)
	return hits
}

type compactHit struct {
	Path           string
	StartLine      uint32
	ScopeStartLine uint32
	ScopeEndLine   uint32
	Line           uint32
	CodeLine       string
	Why            []string
	Score          float64
	NormLine       string
}

func summarizeSearchResults(results []search.Result, opt SearchOptions) ([]compactHit, int) {
	entries := make([]compactHit, 0, len(results))
	for _, hit := range results {
		matchLines := hit.MatchLines
		texts := hit.MatchTexts
		if len(matchLines) == 0 || len(matchLines) != len(texts) {
			line := hit.MatchLine
			if line == 0 {
				line = hit.StartLine
			}
			matchLines = []uint32{line}
			texts = []string{hit.Snippet}
		}
		for i, line := range matchLines {
			codeLine := baseCodeLine(texts[i])
			entries = append(entries, compactHit{
				Path:           hit.Path,
				StartLine:      hit.StartLine,
				ScopeStartLine: hit.ScopeStartLine,
				ScopeEndLine:   hit.ScopeEndLine,
				Line:           line,
				CodeLine:       codeLine,
				Why:            hit.Why,
				Score:          hit.Score,
				NormLine:       normalizeLineKey(codeLine),
			})
		}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Score != entries[j].Score {
			return entries[i].Score > entries[j].Score
		}
		if entries[i].Path != entries[j].Path {
			return entries[i].Path < entries[j].Path
		}
		scopeStartI := entries[i].ScopeStartLine
		scopeStartJ := entries[j].ScopeStartLine
		if scopeStartI == 0 {
			scopeStartI = ^uint32(0)
		}
		if scopeStartJ == 0 {
			scopeStartJ = ^uint32(0)
		}
		if scopeStartI != scopeStartJ {
			return scopeStartI < scopeStartJ
		}
		scopeEndI := entries[i].ScopeEndLine
		scopeEndJ := entries[j].ScopeEndLine
		if scopeEndI == 0 {
			scopeEndI = ^uint32(0)
		}
		if scopeEndJ == 0 {
			scopeEndJ = ^uint32(0)
		}
		if scopeEndI != scopeEndJ {
			return scopeEndI < scopeEndJ
		}
		if entries[i].Line != entries[j].Line {
			return entries[i].Line < entries[j].Line
		}
		return entries[i].NormLine < entries[j].NormLine
	})

	if opt.TopK > 0 && len(entries) > opt.TopK {
		entries = entries[:opt.TopK]
	}
	return entries, len(entries)
}

func baseCodeLine(snippet string) string {
	codeLine := snippet
	if idx := strings.IndexByte(codeLine, '\n'); idx >= 0 {
		codeLine = codeLine[:idx]
	}
	return strings.TrimLeft(codeLine, " \t")
}

func normalizeLineKey(line string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return ""
	}
	return strings.Join(strings.Fields(trimmed), " ")
}
