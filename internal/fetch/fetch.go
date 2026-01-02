package fetch

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

// Request describes a fetch request.
type Request struct {
	IDs      []uint32 `json:"ids"`
	MaxLines int      `json:"max_lines"`
}

// ChunkText contains extracted lines for a chunk.
type ChunkText struct {
	ChunkID      uint32   `json:"chunk_id"`
	Path         string   `json:"path"`
	StartLine    uint32   `json:"start_line"`
	EndLine      uint32   `json:"end_line"`
	ReturnedFrom uint32   `json:"returned_from"`
	ReturnedTo   uint32   `json:"returned_to"`
	Lines        []string `json:"lines"`
}

// Fetch returns chunk text constrained by limits.
func Fetch(root string, ids []uint32, maxLines int) ([]ChunkText, error) {
	chunks, err := index.LoadChunkEntries(store.ChunksPath(root))
	if err != nil {
		return nil, err
	}
	chunkMap := make(map[uint32]index.ChunkEntry, len(chunks))
	for _, ch := range chunks {
		chunkMap[ch.ChunkID] = ch
	}

	return FetchWithChunkMap(root, chunkMap, ids, maxLines)
}

// FetchWithChunkMap returns chunk text constrained by limits using a preloaded chunk map.
func FetchWithChunkMap(root string, chunkMap map[uint32]index.ChunkEntry, ids []uint32, maxLines int) ([]ChunkText, error) {
	if len(ids) > 5 {
		ids = ids[:5]
	}
	if maxLines <= 0 || maxLines > 120 {
		maxLines = 120
	}

	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("resolve root: %w", err)
	}

	var results []ChunkText
	for _, id := range ids {
		ch, ok := chunkMap[id]
		if !ok {
			return nil, fmt.Errorf("chunk %d not found in index", id)
		}
		fullPath, err := resolvePath(rootReal, ch.Path)
		if err != nil {
			return nil, fmt.Errorf("chunk %d path %s rejected: %w", id, ch.Path, err)
		}
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return nil, fmt.Errorf("chunk %d path %s: %w", id, ch.Path, err)
		}

		text := string(data)
		text = strings.ReplaceAll(text, "\r\n", "\n")
		text = strings.ReplaceAll(text, "\r", "\n")
		text = strings.TrimRight(text, "\n")

		var lines []string
		if text != "" {
			lines = strings.Split(text, "\n")
		}

		if len(lines) == 0 {
			results = append(results, ChunkText{
				ChunkID:      ch.ChunkID,
				Path:         ch.Path,
				StartLine:    ch.StartLine,
				EndLine:      ch.EndLine,
				ReturnedFrom: 0,
				ReturnedTo:   0,
				Lines:        []string{},
			})
			continue
		}

		start := int(ch.StartLine)
		if start < 1 {
			start = 1
		}
		if start > len(lines) {
			start = len(lines)
		}

		end := int(ch.EndLine)
		if end < start {
			end = start
		}
		if end > len(lines) {
			end = len(lines)
		}

		returnedTo := end
		if (end - start + 1) > maxLines {
			returnedTo = start + maxLines - 1
		}
		if returnedTo > end {
			returnedTo = end
		}

		var formatted []string
		for i := start; i <= returnedTo; i++ {
			lineText := lines[i-1]
			formatted = append(formatted, fmt.Sprintf("%d| %s", i, lineText))
		}

		results = append(results, ChunkText{
			ChunkID:      ch.ChunkID,
			Path:         ch.Path,
			StartLine:    ch.StartLine,
			EndLine:      ch.EndLine,
			ReturnedFrom: uint32(start),
			ReturnedTo:   uint32(returnedTo),
			Lines:        formatted,
		})
	}

	return results, nil
}

func resolvePath(rootReal string, chunkPath string) (string, error) {
	if filepath.IsAbs(chunkPath) {
		return "", fmt.Errorf("absolute paths are not allowed")
	}
	// Reject any explicit path traversal segments ("..") in the original input.
	// Do this before filepath.Clean so inputs like "a/../b" are rejected per plan.
	raw := filepath.FromSlash(chunkPath)
	if hasDotDotSegment(raw) {
		return "", fmt.Errorf("path traversal detected")
	}
	clean := filepath.Clean(raw)
	if clean == "." || clean == "" {
		return "", fmt.Errorf("invalid path")
	}
	if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path traversal detected")
	}
	full := filepath.Join(rootReal, clean)
	fullReal, err := filepath.EvalSymlinks(full)
	if err != nil {
		return "", err
	}
	separator := string(os.PathSeparator)
	if fullReal != rootReal && !strings.HasPrefix(fullReal, rootReal+separator) {
		return "", fmt.Errorf("path escapes root")
	}
	return fullReal, nil
}

// ResolvePath resolves a repository-relative path while preventing path traversal.
func ResolvePath(root string, path string) (string, error) {
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("resolve root: %w", err)
	}
	return resolvePath(rootReal, path)
}

func hasDotDotSegment(p string) bool {
	// Treat both '/' and '\' as separators so we can reliably detect traversal
	// attempts regardless of platform or client path formatting.
	for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return true
		}
	}
	return false
}
