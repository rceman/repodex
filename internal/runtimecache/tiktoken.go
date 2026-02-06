package runtimecache

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	tiktokenEnv = "TIKTOKEN_CACHE_DIR"
	dataGymEnv  = "DATA_GYM_CACHE_DIR"
)

// TiktokenCacheDir returns the shared repodex cache directory for tokenizer files.
func TiktokenCacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "repodex", "encodings"), nil
}

// EnsureTiktokenEnv sets tokenizer cache env vars when not explicitly configured.
func EnsureTiktokenEnv() (string, error) {
	if v := strings.TrimSpace(os.Getenv(tiktokenEnv)); v != "" {
		return v, nil
	}
	if v := strings.TrimSpace(os.Getenv(dataGymEnv)); v != "" {
		if err := os.Setenv(tiktokenEnv, v); err != nil {
			return "", err
		}
		return v, nil
	}
	dir, err := TiktokenCacheDir()
	if err != nil {
		return "", err
	}
	if err := os.Setenv(tiktokenEnv, dir); err != nil {
		return "", err
	}
	if err := os.Setenv(dataGymEnv, dir); err != nil {
		return "", err
	}
	return dir, nil
}
