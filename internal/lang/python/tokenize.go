package python

import (
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/tokenize"
)

// Tokenize extracts tokens from chunk text and file path using the shared tokenizer.
func Tokenize(path string, chunkText string, cfg config.TokenizationConfig) []string {
	cleaned := strings.ReplaceAll(chunkText, "\\", " ")
	return tokenize.New(cfg).WithPath(path, cleaned)
}
