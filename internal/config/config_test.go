package config

import (
	"strings"
	"testing"
)

func TestApplyOverridesRequiresProfiles(t *testing.T) {
	_, _, err := ApplyOverrides(DefaultRuntimeConfig(), UserConfig{})
	if err == nil {
		t.Fatalf("expected profiles error, got nil")
	}
	if !strings.Contains(err.Error(), "profiles") {
		t.Fatalf("expected profiles error, got: %v", err)
	}
}

func TestApplyOverridesReturnsDefaults(t *testing.T) {
	userCfg := UserConfig{
		Profiles: []string{"ts_js"},
	}
	defaults := DefaultRuntimeConfig()
	cfg, profiles, err := ApplyOverrides(defaults, userCfg)
	if err != nil {
		t.Fatalf("apply overrides: %v", err)
	}
	if len(profiles) != 1 || profiles[0] != "ts_js" {
		t.Fatalf("unexpected profiles: %v", profiles)
	}
	if cfg.Chunk.OverlapLines != defaults.Chunk.OverlapLines {
		t.Fatalf("expected defaults to be preserved")
	}
	if cfg.ReadGuardTimeoutSeconds != 120 {
		t.Fatalf("unexpected read guard timeout default: %d", cfg.ReadGuardTimeoutSeconds)
	}
	if cfg.EnableFileHashInHeaders || cfg.EnableETagInHeaders {
		t.Fatalf("expected header defaults to be false")
	}
	if cfg.LinesSeparator != " " {
		t.Fatalf("unexpected lines separator default: %q", cfg.LinesSeparator)
	}
	if !cfg.CompressSingleLineRanges {
		t.Fatalf("expected single-line compression default to be true")
	}
	if !cfg.MapSingleLineNoRange {
		t.Fatalf("expected single-line no-range default to be true")
	}
	if !cfg.MapSvelteShowGroups {
		t.Fatalf("expected svelte show groups default to be true")
	}
	if cfg.MapSvelteEventValueSeparator != "." {
		t.Fatalf("unexpected event value separator default: %q", cfg.MapSvelteEventValueSeparator)
	}
	if !cfg.MapSvelteHTMLShowEventValue {
		t.Fatalf("expected show event value default to be true")
	}
	if cfg.MapSvelteRegexFallback {
		t.Fatalf("expected regex fallback default to be false")
	}
	if cfg.MapHandlerQualifier != "full" {
		t.Fatalf("unexpected handler qualifier default: %q", cfg.MapHandlerQualifier)
	}
}

func TestApplyOverridesStructureFormatDefault(t *testing.T) {
	userCfg := UserConfig{
		Profiles: []string{"ts_js"},
	}
	cfg, _, err := ApplyOverrides(DefaultRuntimeConfig(), userCfg)
	if err != nil {
		t.Fatalf("apply overrides: %v", err)
	}
	if cfg.StructureFormat != "compact" {
		t.Fatalf("unexpected structure format: %v", cfg.StructureFormat)
	}
}

func TestApplyOverridesStructureFormatCompact(t *testing.T) {
	userCfg := UserConfig{
		Profiles:        []string{"ts_js"},
		StructureFormat: "compact",
	}
	cfg, _, err := ApplyOverrides(DefaultRuntimeConfig(), userCfg)
	if err != nil {
		t.Fatalf("apply overrides: %v", err)
	}
	if cfg.StructureFormat != "compact" {
		t.Fatalf("unexpected structure format: %v", cfg.StructureFormat)
	}
}

func TestApplyOverridesStructureFormatInvalid(t *testing.T) {
	userCfg := UserConfig{
		Profiles:        []string{"ts_js"},
		StructureFormat: "wat",
	}
	if _, _, err := ApplyOverrides(DefaultRuntimeConfig(), userCfg); err == nil {
		t.Fatalf("expected structure_format error")
	}
}

func TestApplyOverridesHeaderFlags(t *testing.T) {
	userCfg := UserConfig{
		Profiles:                []string{"ts_js"},
		ReadGuardTimeoutSeconds: 45,
		EnableFileHashInHeaders: true,
		EnableETagInHeaders:     true,
		LinesSeparator:          ":",
		MapSingleLineNoRange:    boolPtr(false),
		MapSvelteShowGroups:     boolPtr(false),
	}
	cfg, _, err := ApplyOverrides(DefaultRuntimeConfig(), userCfg)
	if err != nil {
		t.Fatalf("apply overrides: %v", err)
	}
	if !cfg.EnableFileHashInHeaders || !cfg.EnableETagInHeaders {
		t.Fatalf("expected header flags to be true")
	}
	if cfg.ReadGuardTimeoutSeconds != 45 {
		t.Fatalf("unexpected read guard timeout: %d", cfg.ReadGuardTimeoutSeconds)
	}
	if cfg.LinesSeparator != ":" {
		t.Fatalf("unexpected lines separator: %q", cfg.LinesSeparator)
	}
	if cfg.CompressSingleLineRanges {
		t.Fatalf("expected single-line compression override to be false")
	}
	if cfg.MapSvelteShowGroups {
		t.Fatalf("expected svelte show groups override to be false")
	}
}

func TestApplyOverridesReadGuardTimeoutFallback(t *testing.T) {
	userCfg := UserConfig{
		Profiles:                []string{"ts_js"},
		ReadGuardTimeoutSeconds: 5000,
	}
	cfg, _, err := ApplyOverrides(DefaultRuntimeConfig(), userCfg)
	if err != nil {
		t.Fatalf("apply overrides: %v", err)
	}
	if cfg.ReadGuardTimeoutSeconds != 120 {
		t.Fatalf("expected fallback timeout, got %d", cfg.ReadGuardTimeoutSeconds)
	}
}

func TestApplyOverridesSingleLineNoRange(t *testing.T) {
	userCfg := UserConfig{
		Profiles:             []string{"ts_js"},
		MapSingleLineNoRange: boolPtr(true),
	}
	cfg, _, err := ApplyOverrides(DefaultRuntimeConfig(), userCfg)
	if err != nil {
		t.Fatalf("apply overrides: %v", err)
	}
	if !cfg.MapSingleLineNoRange {
		t.Fatalf("expected map_single_line_no_range to win")
	}
	if !cfg.CompressSingleLineRanges {
		t.Fatalf("expected map_single_line_no_range to override compression")
	}
}

func TestApplyOverridesSvelteConfig(t *testing.T) {
	userCfg := UserConfig{
		Profiles:                     []string{"ts_js"},
		MapSvelteShowGroups:          boolPtr(false),
		MapSvelteTagAttrFilter:       []string{"class"},
		MapSvelteComponentAttrFilter: []string{"bar"},
		MapSvelteEventValueSeparator: "=",
		MapSvelteHTMLShowEventValue:  boolPtr(false),
		MapSvelteRegexFallback:       boolPtr(true),
		MapHandlerQualifier:          "tail",
	}
	cfg, _, err := ApplyOverrides(DefaultRuntimeConfig(), userCfg)
	if err != nil {
		t.Fatalf("apply overrides: %v", err)
	}
	if cfg.MapSvelteShowGroups {
		t.Fatalf("expected map_svelte_show_groups override to be false")
	}
	if len(cfg.MapSvelteTagAttrFilter) != 1 || cfg.MapSvelteTagAttrFilter[0] != "class" {
		t.Fatalf("unexpected tag attr filter: %v", cfg.MapSvelteTagAttrFilter)
	}
	if len(cfg.MapSvelteComponentAttrFilter) != 1 || cfg.MapSvelteComponentAttrFilter[0] != "bar" {
		t.Fatalf("unexpected component attr filter: %v", cfg.MapSvelteComponentAttrFilter)
	}
	if cfg.MapSvelteEventValueSeparator != "=" {
		t.Fatalf("unexpected event value separator: %q", cfg.MapSvelteEventValueSeparator)
	}
	if cfg.MapSvelteHTMLShowEventValue {
		t.Fatalf("expected show event value override to be false")
	}
	if cfg.MapHandlerQualifier != "tail" {
		t.Fatalf("unexpected handler qualifier: %q", cfg.MapHandlerQualifier)
	}
	if !cfg.MapSvelteRegexFallback {
		t.Fatalf("expected regex fallback override to be true")
	}
}

func boolPtr(value bool) *bool {
	return &value
}
