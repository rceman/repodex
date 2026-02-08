package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/memkit/repodex/internal/runtimecache"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fail("getwd", err)
	}
	root, err = filepath.Abs(root)
	if err != nil {
		fail("abs", err)
	}
	buildTime := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	ldflags := fmt.Sprintf("-X github.com/memkit/repodex/internal/buildinfo.BuildTime=%s -X github.com/memkit/repodex/internal/buildinfo.SourceRoot=%s", buildTime, root)

	cmd := exec.Command("go", "install", "-buildvcs=false", "-ldflags", ldflags, "./cmd/repodex")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		fail("go install", err)
	}

	cacheDir, err := runtimecache.TiktokenCacheDir()
	if err != nil {
		fail("resolve tokenizer cache dir", err)
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		fail("create tokenizer cache dir", err)
	}

	bootstrap := exec.Command("go", "run", "./cmd/tokenizer", "-enc", "o200k_base")
	bootstrap.Stdout = os.Stdout
	bootstrap.Stderr = os.Stderr
	bootstrap.Env = append(os.Environ(),
		"TIKTOKEN_CACHE_DIR="+cacheDir,
		"DATA_GYM_CACHE_DIR="+cacheDir,
	)
	if err := bootstrap.Run(); err != nil {
		fail("bootstrap o200k_base tokenizer cache", err)
	}
}

func fail(step string, err error) {
	_, _ = fmt.Fprintf(os.Stderr, "%s: %v\n", step, err)
	os.Exit(1)
}
