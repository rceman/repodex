package treesitter

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var (
	cliOnce sync.Once
	cliPath string
	cliErr  error
)

// Extract runs the embedded tree-sitter CLI to parse Svelte HTML nodes.
func Extract(src []byte) (*Result, error) {
	path, err := ensureCLI()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(path)
	cmd.Stdin = bytes.NewReader(src)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("svelte tree-sitter CLI failed: %s", msg)
	}
	var out Result
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return nil, fmt.Errorf("svelte tree-sitter CLI decode failed: %w", err)
	}
	return &out, nil
}

// DeleteTree is a no-op for CLI-backed parsing.
func DeleteTree(tree *Tree) {
	_ = tree
}

func ensureCLI() (string, error) {
	cliOnce.Do(func() {
		data, err := embeddedBinary()
		if err != nil {
			cliErr = err
			return
		}
		if len(data) == 0 {
			cliErr = errNoLanguage
			return
		}
		cacheDir, err := os.UserCacheDir()
		if err != nil {
			cliErr = err
			return
		}
		sum := sha256.Sum256(data)
		dir := filepath.Join(cacheDir, "repodex", "tree_sitter")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			cliErr = err
			return
		}
		name := fmt.Sprintf("repodex-tree-sitter-svelte-%x", sum[:8])
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		path := filepath.Join(dir, name)
		if err := writeFileIfNeeded(path, data); err != nil {
			cliErr = err
			return
		}
		cliPath = path
	})
	return cliPath, cliErr
}

func writeFileIfNeeded(path string, data []byte) error {
	info, err := os.Stat(path)
	if err == nil && info.Size() == int64(len(data)) {
		return nil
	}
	if err := os.WriteFile(path, data, 0o700); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return os.Chmod(path, 0o700)
	}
	return nil
}
