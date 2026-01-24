package python

import (
	"strings"
	"unicode/utf8"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/lang"
	"github.com/memkit/repodex/internal/textutil"
)

// ChunkFile splits a Python file into chunk drafts using simple line ranges.
func ChunkFile(_ string, content []byte, cfg config.ChunkingConfig, limits config.LimitsConfig) ([]lang.ChunkDraft, error) {
	normalized := textutil.NormalizeNewlinesString(string(content))
	lines := strings.Split(normalized, "\n")
	if len(lines) == 0 {
		return nil, nil
	}
	start := 1
	end := len(lines)
	if cfg.MaxLines <= 0 {
		cfg.MaxLines = end
	}
	chunks := splitRange(start, end, cfg.MaxLines, cfg.OverlapLines)
	drafts := make([]lang.ChunkDraft, 0, len(chunks))
	for _, c := range chunks {
		snip := buildSnippet(lines, c.start, c.end, limits.MaxSnippetBytes)
		drafts = append(drafts, lang.ChunkDraft{
			StartLine: uint32(c.start),
			EndLine:   uint32(c.end),
			Snippet:   snip,
		})
	}
	return drafts, nil
}

type chunkRange struct {
	start int
	end   int
}

func splitRange(start, end, maxLines, overlap int) []chunkRange {
	if start > end {
		return nil
	}
	if maxLines <= 0 {
		maxLines = end - start + 1
	}
	if overlap < 0 {
		overlap = 0
	}
	var chunks []chunkRange
	for {
		curEnd := start + maxLines - 1
		if curEnd > end {
			curEnd = end
		}
		chunks = append(chunks, chunkRange{start: start, end: curEnd})
		if curEnd == end {
			break
		}
		nextStart := curEnd - overlap + 1
		if nextStart <= start {
			nextStart = curEnd + 1
		}
		start = nextStart
	}
	return chunks
}

func buildSnippet(lines []string, start, end int, maxBytes int) string {
	var picked []string
	for i := start - 1; i < end && len(picked) < 3; i++ {
		if i < 0 || i >= len(lines) {
			break
		}
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		picked = append(picked, line)
	}
	snippet := strings.Join(picked, "\n")
	if maxBytes > 0 {
		b := []byte(snippet)
		if len(b) > maxBytes {
			b = b[:maxBytes]
			for len(b) > 0 && !utf8.Valid(b) {
				b = b[:len(b)-1]
			}
			snippet = string(b)
		}
	}
	return snippet
}
