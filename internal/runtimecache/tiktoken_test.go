package runtimecache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureTiktokenEnvSetsDefaults(t *testing.T) {
	t.Setenv(tiktokenEnv, "")
	t.Setenv(dataGymEnv, "")

	dir, err := EnsureTiktokenEnv()
	if err != nil {
		t.Fatalf("EnsureTiktokenEnv error: %v", err)
	}
	if dir == "" {
		t.Fatal("EnsureTiktokenEnv returned empty dir")
	}
	if got := os.Getenv(tiktokenEnv); got != dir {
		t.Fatalf("TIKTOKEN_CACHE_DIR=%q, want %q", got, dir)
	}
	if got := os.Getenv(dataGymEnv); got != dir {
		t.Fatalf("DATA_GYM_CACHE_DIR=%q, want %q", got, dir)
	}
	base, err := os.UserCacheDir()
	if err != nil {
		t.Fatalf("UserCacheDir error: %v", err)
	}
	want := filepath.Join(base, "repodex", "encodings")
	if dir != want {
		t.Fatalf("cache dir=%q, want %q", dir, want)
	}
}

func TestEnsureTiktokenEnvUsesDataGym(t *testing.T) {
	t.Setenv(tiktokenEnv, "")
	t.Setenv(dataGymEnv, "/tmp/repodex-token-test")

	dir, err := EnsureTiktokenEnv()
	if err != nil {
		t.Fatalf("EnsureTiktokenEnv error: %v", err)
	}
	if dir != "/tmp/repodex-token-test" {
		t.Fatalf("cache dir=%q, want %q", dir, "/tmp/repodex-token-test")
	}
	if got := os.Getenv(tiktokenEnv); got != "/tmp/repodex-token-test" {
		t.Fatalf("TIKTOKEN_CACHE_DIR=%q, want %q", got, "/tmp/repodex-token-test")
	}
}
