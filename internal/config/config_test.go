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
	if cfg.EnableFileHashInHeaders || cfg.EnableETagInHeaders {
		t.Fatalf("expected header defaults to be false")
	}
	if cfg.LinesSeparator != " " {
		t.Fatalf("unexpected lines separator default: %q", cfg.LinesSeparator)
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
		EnableFileHashInHeaders: true,
		EnableETagInHeaders:     true,
		LinesSeparator:          ":",
	}
	cfg, _, err := ApplyOverrides(DefaultRuntimeConfig(), userCfg)
	if err != nil {
		t.Fatalf("apply overrides: %v", err)
	}
	if !cfg.EnableFileHashInHeaders || !cfg.EnableETagInHeaders {
		t.Fatalf("expected header flags to be true")
	}
	if cfg.LinesSeparator != ":" {
		t.Fatalf("unexpected lines separator: %q", cfg.LinesSeparator)
	}
}
