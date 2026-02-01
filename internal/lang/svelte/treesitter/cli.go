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

	"github.com/memkit/repodex/internal/treesitter"
)

var (
	cliMu       sync.Mutex
	cliPath     string
	cliDataOnce sync.Once
	cliData     []byte
	cliSum      [32]byte
	cliDataErr  error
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
	data, sum, err := embeddedData()
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("repodex-tree-sitter-svelte-%x", sum[:8])
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	dir, err := resolveCacheDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)

	cliMu.Lock()
	defer cliMu.Unlock()
	if cliPath == path {
		if _, err := os.Stat(path); err == nil {
			return cliPath, nil
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := writeFileIfNeeded(path, data); err != nil {
		return "", err
	}
	cliPath = path
	return cliPath, nil
}

func embeddedData() ([]byte, [32]byte, error) {
	cliDataOnce.Do(func() {
		data, err := embeddedBinary()
		if err != nil {
			cliDataErr = err
			return
		}
		if len(data) == 0 {
			cliDataErr = errNoLanguage
			return
		}
		cliSum = sha256.Sum256(data)
		cliData = data
	})
	return cliData, cliSum, cliDataErr
}

func resolveCacheDir() (string, error) {
	dir := strings.TrimSpace(treesitter.CacheDir())
	if dir != "" {
		return dir, nil
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "repodex", "tree_sitter"), nil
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
