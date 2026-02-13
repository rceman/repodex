package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Config holds the root configuration for Repodex.
type Config struct {
	Scan                         ScanConfig
	Chunk                        ChunkingConfig
	Token                        TokenizationConfig
	Limits                       LimitsConfig
	ReadGuardTimeoutSeconds      int
	StructureFormat              string
	EnableFileHashInHeaders      bool
	EnableETagInHeaders          bool
	LinesSeparator               string
	CompressSingleLineRanges     bool
	MapSingleLineNoRange         bool
	MapSvelteShowGroups          bool
	MapSvelteTagAttrFilter       []string
	MapSvelteComponentAttrFilter []string
	MapSvelteComponentExprPolicy string
	MapSvelteEventValueSeparator string
	MapSvelteHTMLShowEventValue  bool
	MapSvelteRegexFallback       bool
	MapHandlerQualifier          string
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
	Profiles                     []string `json:"profiles"`
	PreviewAllow                 []string `json:"preview_allow,omitempty"`
	ReadGuardTimeoutSeconds      int      `json:"read_guard_timeout_seconds,omitempty"`
	StructureFormat              string   `json:"structure_format,omitempty"`
	EnableFileHashInHeaders      bool     `json:"enable_file_hash_in_headers,omitempty"`
	EnableETagInHeaders          bool     `json:"enable_etag_in_headers,omitempty"`
	LinesSeparator               string   `json:"lines_separator,omitempty"`
	MapSingleLineNoRange         *bool    `json:"map_single_line_no_range,omitempty"`
	MapSvelteShowGroups          *bool    `json:"map_svelte_show_groups,omitempty"`
	MapSvelteTagAttrFilter       []string `json:"map_svelte_tag_attr_filter,omitempty"`
	MapSvelteComponentAttrFilter []string `json:"map_svelte_component_attr_filter,omitempty"`
	MapSvelteComponentExprPolicy string   `json:"map_svelte_component_expr_policy,omitempty"`
	MapSvelteEventValueSeparator string   `json:"map_svelte_event_value_separator,omitempty"`
	MapSvelteHTMLShowEventValue  *bool    `json:"map_svelte_html_show_event_value,omitempty"`
	MapSvelteRegexFallback       *bool    `json:"map_svelte_regex_fallback,omitempty"`
	MapHandlerQualifier          string   `json:"map_handler_qualifier,omitempty"`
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
		ReadGuardTimeoutSeconds:      120,
		StructureFormat:              "compact",
		EnableFileHashInHeaders:      false,
		EnableETagInHeaders:          false,
		LinesSeparator:               " ",
		CompressSingleLineRanges:     true,
		MapSingleLineNoRange:         true,
		MapSvelteShowGroups:          true,
		MapSvelteTagAttrFilter:       []string{"id", "class", "on:*"},
		MapSvelteComponentAttrFilter: nil,
		MapSvelteComponentExprPolicy: "literal_only",
		MapSvelteEventValueSeparator: ".",
		MapSvelteHTMLShowEventValue:  true,
		MapSvelteRegexFallback:       false,
		MapHandlerQualifier:          "full",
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
	cfg.ReadGuardTimeoutSeconds = sanitizeReadGuardTimeout(user.ReadGuardTimeoutSeconds, defaults.ReadGuardTimeoutSeconds)
	cfg.EnableFileHashInHeaders = user.EnableFileHashInHeaders
	cfg.EnableETagInHeaders = user.EnableETagInHeaders
	if user.LinesSeparator != "" {
		cfg.LinesSeparator = user.LinesSeparator
	}
	if user.MapSingleLineNoRange != nil {
		cfg.MapSingleLineNoRange = *user.MapSingleLineNoRange
		cfg.CompressSingleLineRanges = *user.MapSingleLineNoRange
	}
	if user.MapSvelteShowGroups != nil {
		cfg.MapSvelteShowGroups = *user.MapSvelteShowGroups
	}
	if user.MapSvelteTagAttrFilter != nil {
		cfg.MapSvelteTagAttrFilter = sanitizeSvelteAttrFilter(user.MapSvelteTagAttrFilter)
	}
	if user.MapSvelteComponentAttrFilter != nil {
		cfg.MapSvelteComponentAttrFilter = sanitizeSvelteAttrFilter(user.MapSvelteComponentAttrFilter)
	}
	if user.MapSvelteEventValueSeparator != "" {
		trimmed := strings.TrimSpace(user.MapSvelteEventValueSeparator)
		if trimmed != "" {
			cfg.MapSvelteEventValueSeparator = trimmed
		}
	}
	if user.MapSvelteHTMLShowEventValue != nil {
		cfg.MapSvelteHTMLShowEventValue = *user.MapSvelteHTMLShowEventValue
	}
	if user.MapSvelteRegexFallback != nil {
		cfg.MapSvelteRegexFallback = *user.MapSvelteRegexFallback
	}
	exprPolicy, err := sanitizeSvelteExprPolicy(user.MapSvelteComponentExprPolicy, defaults.MapSvelteComponentExprPolicy)
	if err != nil {
		return Config{}, nil, err
	}
	cfg.MapSvelteComponentExprPolicy = exprPolicy
	cfg.MapHandlerQualifier = sanitizeHandlerQualifier(user.MapHandlerQualifier, defaults.MapHandlerQualifier)
	return cfg, profiles, nil
}

func sanitizeReadGuardTimeout(value int, fallback int) int {
	if fallback < 1 {
		fallback = 120
	}
	if value == 0 {
		return fallback
	}
	if value < 1 || value > 3600 {
		return fallback
	}
	return value
}

func sanitizeSvelteAttrFilter(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, raw := range values {
		item := strings.ToLower(strings.TrimSpace(raw))
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

func sanitizeSvelteExprPolicy(value string, fallback string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" {
		return fallback, nil
	}
	switch trimmed {
	case "all", "literal_only":
		return trimmed, nil
	default:
		return "", fmt.Errorf("invalid map_svelte_component_expr_policy: %s", value)
	}
}

func sanitizeHandlerQualifier(value string, fallback string) string {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" {
		return fallback
	}
	switch trimmed {
	case "full", "tail", "drop_prefix":
		return trimmed
	default:
		return fallback
	}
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
