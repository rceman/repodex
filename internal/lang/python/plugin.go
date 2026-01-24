package python

import (
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/lang"
)

// PythonPlugin exposes chunking/tokenization for Python files.
type PythonPlugin struct{}

func (PythonPlugin) ID() string {
	return "python"
}

func (PythonPlugin) Match(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".py") || strings.HasSuffix(lower, ".pyi") || strings.HasSuffix(lower, ".pyw")
}

func (PythonPlugin) ChunkFile(path string, content []byte, cfg config.ChunkingConfig, limits config.LimitsConfig) ([]lang.ChunkDraft, error) {
	return ChunkFile(path, content, cfg, limits)
}

func (PythonPlugin) TokenizeChunk(path string, chunkText string, cfg config.TokenizationConfig) []string {
	return Tokenize(path, chunkText, cfg)
}
