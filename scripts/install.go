package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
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

	cmd := exec.Command("go", "install", "-ldflags", ldflags, "./cmd/repodex")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		fail("go install", err)
	}
}

func fail(step string, err error) {
	_, _ = fmt.Fprintf(os.Stderr, "%s: %v\n", step, err)
	os.Exit(1)
}
