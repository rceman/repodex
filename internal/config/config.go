package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Config holds the root configuration for Repodex.
type Config struct {
	Scan                    ScanConfig
	Chunk                   ChunkingConfig
	Token                   TokenizationConfig
	Limits                  LimitsConfig
	StructureFormat         string
	EnableFileHashInHeaders bool
	EnableETagInHeaders     bool
	LinesSeparator          string
}

// ChunkingConfig configures how files are chunked.
type ChunkingConfig struct {
	MaxLines      int `json:"MaxLines"`
	OverlapLines  int `json:"OverlapLines"`
	MinChunkLines int `json:"MinChunkLines"`
}

// TokenizationConfig configures token extraction.
type TokenizationConfig struct {
	MinTokenLen            int      `json:"MinTokenLen"`
	MaxTokenLen            int      `json:"MaxTokenLen"`
	DropHexLen             int      `json:"DropHexLen"`
	AllowShortTokens       []string `json:"AllowShortTokens"`
	StopWords              []string `json:"StopWords"`
	TokenizeStringLiterals bool     `json:"TokenizeStringLiterals"`
	MaxFileBytesCode       int64    `json:"MaxFileBytesCode"`
	PathStripSuffixes      []string `json:"PathStripSuffixes"`
	PathStripExts          []string `json:"PathStripExts"`
}

// ScanConfig controls scanning behavior.
type ScanConfig struct {
	MaxTextFileSizeBytes int64 `json:"MaxTextFileSizeBytes"`
	PreviewAllow         []string
}

// LimitsConfig controls output limits.
type LimitsConfig struct {
	MaxSnippetBytes int `json:"MaxSnippetBytes"`
}

const IndexVersion = 1

// UserConfig holds user overrides stored on disk.
type UserConfig struct {
	Profiles                []string `json:"profiles"`
	PreviewAllow            []string `json:"preview_allow,omitempty"`
	StructureFormat         string   `json:"structure_format,omitempty"`
	EnableFileHashInHeaders bool     `json:"enable_file_hash_in_headers,omitempty"`
	EnableETagInHeaders     bool     `json:"enable_etag_in_headers,omitempty"`
	LinesSeparator          string   `json:"lines_separator,omitempty"`
}

// DefaultRuntimeConfig returns a Config populated with defaults.
func DefaultRuntimeConfig() Config {
	return Config{
		Scan: ScanConfig{
			MaxTextFileSizeBytes: 1024 * 1024,
		},
		Chunk: ChunkingConfig{
			MaxLines:      200,
			OverlapLines:  20,
			MinChunkLines: 20,
		},
		Token: TokenizationConfig{
			MinTokenLen:            3,
			MaxTokenLen:            64,
			DropHexLen:             16,
			AllowShortTokens:       []string{"api", "jwt", "url", "ui", "css", "tsx", "jsx", "dom", "id"},
			StopWords:              defaultStopWords(),
			TokenizeStringLiterals: true,
			MaxFileBytesCode:       2 * 1024 * 1024,
		},
		Limits: LimitsConfig{
			MaxSnippetBytes: 800,
		},
		StructureFormat:         "compact",
		EnableFileHashInHeaders: false,
		EnableETagInHeaders:     false,
		LinesSeparator:          " ",
	}
}

func defaultStopWords() []string {
	return []string{
		"const", "let", "var", "function", "return", "export", "import", "from",
		"class", "interface", "type", "enum", "extends", "implements", "new",
		"this", "super", "public", "private", "protected", "readonly", "async",
		"await", "if", "else", "switch", "case", "for", "while", "do", "break",
		"continue", "try", "catch", "finally", "throw", "true", "false", "null",
		"undefined",
	}
}

// SaveUserConfig writes the user config to disk.
func SaveUserConfig(path string, cfg UserConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// LoadUserConfig reads a user config from disk and returns the parsed config along with raw bytes.
func LoadUserConfig(path string) (UserConfig, []byte, error) {
	var cfg UserConfig
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, nil, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, nil, err
	}
	return cfg, data, nil
}

// ApplyOverrides merges a user config into runtime defaults.
func ApplyOverrides(defaults Config, user UserConfig) (Config, []string, error) {
	profiles := sanitizeProfiles(user.Profiles)
	if len(profiles) == 0 {
		return Config{}, nil, fmt.Errorf("profiles are required in .repodex.json")
	}
	allow, err := sanitizePreviewAllow(user.PreviewAllow)
	if err != nil {
		return Config{}, nil, err
	}
	format, err := sanitizeStructureFormat(user.StructureFormat, defaults.StructureFormat)
	if err != nil {
		return Config{}, nil, err
	}
	cfg := defaults
	cfg.Scan.PreviewAllow = allow
	cfg.StructureFormat = format
	cfg.EnableFileHashInHeaders = user.EnableFileHashInHeaders
	cfg.EnableETagInHeaders = user.EnableETagInHeaders
	if user.LinesSeparator != "" {
		cfg.LinesSeparator = user.LinesSeparator
	}
	return cfg, profiles, nil
}

func sanitizeProfiles(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func sanitizePreviewAllow(values []string) ([]string, error) {
	if len(values) == 0 {
		return nil, nil
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, raw := range values {
		item := strings.TrimSpace(raw)
		if item == "" {
			continue
		}
		item = strings.ReplaceAll(item, "\\", "/")
		item = strings.TrimPrefix(item, "./")
		item = strings.TrimPrefix(item, "/")
		item = strings.TrimSuffix(item, "/")
		if item == "" {
			continue
		}
		if strings.Contains(item, ":") {
			return nil, fmt.Errorf("preview_allow must be relative to repo root: %s", item)
		}
		for _, part := range strings.Split(item, "/") {
			if part == ".." {
				return nil, fmt.Errorf("preview_allow cannot contain '..': %s", item)
			}
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out, nil
}

func sanitizeStructureFormat(value string, fallback string) (string, error) {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	if trimmed == "" {
		trimmed = strings.TrimSpace(strings.ToLower(fallback))
	}
	switch trimmed {
	case "":
		return "compact", nil
	case "original", "compact":
		return trimmed, nil
	default:
		return "", fmt.Errorf("structure_format must be original or compact")
	}
}
