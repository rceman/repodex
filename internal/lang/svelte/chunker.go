package svelte

import (
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/textutil"
)

// ChunkFile splits a Svelte file into line-based chunks.
func ChunkFile(_ string, content []byte, cfg config.ChunkingConfig, limits config.LimitsConfig) ([]lang.ChunkDraft, error) {
	normalized := textutil.NormalizeNewlinesString(string(content))
	lines := strings.Split(normalized, "\n")
	if len(lines) == 0 {
		return nil, nil
	}
	maxLines := cfg.MaxLines
	if maxLines <= 0 {
		maxLines = len(lines)
	}
	overlap := cfg.OverlapLines
	if overlap < 0 {
		overlap = 0
	}
	ranges := splitRange(1, len(lines), maxLines, overlap)

	drafts := make([]lang.ChunkDraft, 0, len(ranges))
	for _, r := range ranges {
		snippet := buildSnippet(lines, r.start, r.end, limits.MaxSnippetBytes)
		drafts = append(drafts, lang.ChunkDraft{
			StartLine: uint32(r.start),
			EndLine:   uint32(r.end),
			Snippet:   snippet,
		})
	}
	return drafts, nil
}

type chunkRange struct {
	start int
	end   int
}

func splitRange(start int, end int, maxLines int, overlap int) []chunkRange {
	if start > end || maxLines <= 0 {
		return nil
	}
	var ranges []chunkRange
	step := maxLines - overlap
	if step < 1 {
		step = maxLines
	}
	for s := start; s <= end; s += step {
		e := s + maxLines - 1
		if e > end {
			e = end
		}
		ranges = append(ranges, chunkRange{start: s, end: e})
		if e == end {
			break
		}
	}
	return ranges
}

func buildSnippet(lines []string, start int, end int, maxBytes int) string {
	if start < 1 {
		start = 1
	}
	if end > len(lines) {
		end = len(lines)
	}
	if start > end {
		return ""
	}
	var builder strings.Builder
	for i := start - 1; i < end; i++ {
		if maxBytes > 0 && builder.Len() >= maxBytes {
			break
		}
		builder.WriteString(lines[i])
		if i < end-1 {
			builder.WriteString("\n")
		}
	}
	snippet := builder.String()
	if maxBytes > 0 && len(snippet) > maxBytes {
		return snippet[:maxBytes]
	}
	return snippet
}
