package rust

import (
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/lang"
)

// RustPlugin exposes chunking/tokenization for Rust files.
type RustPlugin struct{}

func (RustPlugin) ID() string {
	return "rust"
}

func (RustPlugin) Match(path string) bool {
	return strings.HasSuffix(strings.ToLower(path), ".rs")
}

func (RustPlugin) ChunkFile(path string, content []byte, cfg config.ChunkingConfig, limits config.LimitsConfig) ([]lang.ChunkDraft, error) {
	return ChunkFile(path, content, cfg, limits)
}

func (RustPlugin) TokenizeChunk(path string, chunkText string, cfg config.TokenizationConfig) []string {
	return Tokenize(path, chunkText, cfg)
}
