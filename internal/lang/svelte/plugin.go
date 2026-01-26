package svelte

import (
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/lang"
)

type SveltePlugin struct{}

func (SveltePlugin) ID() string {
	return "svelte"
}

func (SveltePlugin) Match(path string) bool {
	return strings.HasSuffix(strings.ToLower(path), ".svelte")
}

func (SveltePlugin) ChunkFile(path string, content []byte, cfg config.ChunkingConfig, limits config.LimitsConfig) ([]lang.ChunkDraft, error) {
	return ChunkFile(path, content, cfg, limits)
}

func (SveltePlugin) TokenizeChunk(path string, chunkText string, cfg config.TokenizationConfig) []string {
	return Tokenize(path, chunkText, cfg)
}
