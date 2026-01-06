package php

import (
	"path/filepath"
	"strings"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/lang"
)

// PHPPlugin implements LanguagePlugin for PHP.
type PHPPlugin struct{}

func (p PHPPlugin) ID() string {
	return "php"
}

func (p PHPPlugin) Match(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".php"
}

func (p PHPPlugin) ChunkFile(path string, content []byte, cfg config.ChunkingConfig, limits config.LimitsConfig) ([]lang.ChunkDraft, error) {
	return ChunkFile(path, content, cfg, limits)
}

func (p PHPPlugin) TokenizeChunk(path string, chunkText string, cfg config.TokenizationConfig) []string {
	return Tokenize(path, chunkText, cfg)
}
