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
