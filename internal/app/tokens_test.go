package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tiktoken "github.com/pkoukk/tiktoken-go"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/hash"
	"github.com/memkit/repodex/internal/index"
	"github.com/memkit/repodex/internal/store"
)

func TestRunTokensAll(t *testing.T) {
	root := t.TempDir()
	aContent := "alpha beta\n"
	bContent := "gamma delta epsilon\n"
	writeTokensFile(t, root, "a.ts", aContent)
	writeTokensFile(t, root, "dir/b.ts", bContent)
	writeTokensFile(t, root, "dir/c.png", "binary")
	writeTokensConfig(t, root)

	files := []index.FileEntry{
		{FileID: 1, Path: "a.ts", Size: int64(len(aContent))},
		{FileID: 2, Path: "dir/b.ts", Size: int64(len(bContent))},
		{FileID: 3, Path: "dir/c.png", Size: 6},
	}
	writeTokenIndex(t, root, files)

	out, err := captureTokensStdout(t, func() error {
		return runTokens(root, "", false)
	})
	if err != nil {
		t.Fatalf("run tokens: %v", err)
	}
	want := fmt.Sprintf("~%d dir/b.ts\n~%d a.ts\n", approxTokens(bContent), approxTokens(aContent))
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunTokensPath(t *testing.T) {
	root := t.TempDir()
	aContent := "alpha beta\n"
	bContent := "gamma delta epsilon\n"
	writeTokensFile(t, root, "a.ts", aContent)
	writeTokensFile(t, root, "dir/b.ts", bContent)
	writeTokensFile(t, root, "dir/c.png", "binary")
	writeTokensConfig(t, root)

	files := []index.FileEntry{
		{FileID: 1, Path: "a.ts", Size: int64(len(aContent))},
		{FileID: 2, Path: "dir/b.ts", Size: int64(len(bContent))},
		{FileID: 3, Path: "dir/c.png", Size: 6},
	}
	writeTokenIndex(t, root, files)

	out, err := captureTokensStdout(t, func() error {
		return runTokens(root, "dir", false)
	})
	if err != nil {
		t.Fatalf("run tokens: %v", err)
	}
	want := fmt.Sprintf("~%d dir/b.ts\n", approxTokens(bContent))
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunTokensFile(t *testing.T) {
	root := t.TempDir()
	content := "alpha beta\n"
	writeTokensFile(t, root, "a.ts", content)
	writeTokensConfig(t, root)
	files := []index.FileEntry{
		{FileID: 1, Path: "a.ts", Size: int64(len(content))},
	}
	writeTokenIndex(t, root, files)

	out, err := captureTokensStdout(t, func() error {
		return runTokens(root, "a.ts", false)
	})
	if err != nil {
		t.Fatalf("run tokens: %v", err)
	}
	want := fmt.Sprintf("%d\n", exactTokens(t, content))
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunTokensFileOutOfScope(t *testing.T) {
	root := t.TempDir()
	content := "alpha beta\n"
	writeTokensFile(t, root, "note.md", content)
	writeTokensConfig(t, root)
	writeTokenIndex(t, root, nil)

	out, err := captureTokensStdout(t, func() error {
		return runTokens(root, "note.md", false)
	})
	if err != nil {
		t.Fatalf("run tokens: %v", err)
	}
	want := fmt.Sprintf("%d\n", exactTokens(t, content))
	if out != want {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunTokensCacheInvalidatesOnIndexChange(t *testing.T) {
	root := t.TempDir()
	contentA := strings.Repeat("alpha beta gamma delta ", 20)
	contentB := strings.Repeat("alpha beta gamma delta epsilon ", 20)
	writeTokensFile(t, root, "a.ts", contentA)
	writeTokensConfig(t, root)
	runGit(t, root, "config", "user.email", "test@example.com")
	runGit(t, root, "config", "user.name", "Test User")
	runGit(t, root, "add", ".")
	runGit(t, root, "commit", "-m", "initial")
	entryA := tokenEntryForFile(t, root, "a.ts", 1)
	writeTokenIndex(t, root, []index.FileEntry{entryA})

	outA, err := captureTokensStdout(t, func() error {
		return runTokens(root, "a.ts", false)
	})
	if err != nil {
		t.Fatalf("run tokens: %v", err)
	}
	wantA := fmt.Sprintf("%d\n", exactTokens(t, contentA))
	if outA != wantA {
		t.Fatalf("unexpected output: %q", outA)
	}
	if _, err := os.Stat(tokensCachePath(root)); err != nil {
		t.Fatalf("expected cache file: %v", err)
	}

	writeTokensFile(t, root, "a.ts", contentB)
	entryB := tokenEntryForFile(t, root, "a.ts", 1)
	writeTokenIndex(t, root, []index.FileEntry{entryB})

	outB, err := captureTokensStdout(t, func() error {
		return runTokens(root, "a.ts", false)
	})
	if err != nil {
		t.Fatalf("run tokens: %v", err)
	}
	wantB := fmt.Sprintf("%d\n", exactTokens(t, contentB))
	if outB != wantB {
		t.Fatalf("unexpected output: %q", outB)
	}
}

func TestRunTokensSkipsBinary(t *testing.T) {
	root := t.TempDir()
	writeTokensFile(t, root, "dir/c.png", "binary")
	writeTokensConfig(t, root)
	files := []index.FileEntry{
		{FileID: 1, Path: "dir/c.png", Size: 6},
	}
	writeTokenIndex(t, root, files)

	_, err := captureTokensStdout(t, func() error {
		return runTokens(root, "dir/c.png", false)
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "not eligible") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunTokensTiming(t *testing.T) {
	root := t.TempDir()
	content := "alpha beta\n"
	writeTokensFile(t, root, "a.ts", content)
	writeTokensConfig(t, root)
	files := []index.FileEntry{
		{FileID: 1, Path: "a.ts", Size: int64(len(content))},
	}
	writeTokenIndex(t, root, files)

	out, err := captureTokensStdout(t, func() error {
		return runTokens(root, "a.ts", true)
	})
	if err != nil {
		t.Fatalf("run tokens: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	want := fmt.Sprintf("%d", exactTokens(t, content))
	if lines[0] != want {
		t.Fatalf("unexpected count: %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "> exec time : ") {
		t.Fatalf("unexpected timing line: %q", lines[1])
	}
}

func approxTokens(content string) int {
	return int(float64(len([]byte(content))) / 3.25)
}

func exactTokens(t *testing.T, content string) int {
	t.Helper()
	tke, err := tiktoken.GetEncoding(tokenEncoding)
	if err != nil {
		t.Fatalf("tokenizer: %v", err)
	}
	return len(tke.Encode(content, nil, nil))
}

func writeTokensFile(t *testing.T, root string, rel string, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func tokenEntryForFile(t *testing.T, root string, rel string, fileID uint32) index.FileEntry {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Stat(full)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	file, err := os.Open(full)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() {
		_ = file.Close()
	}()
	sum, err := hash.Sum64Reader(file)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	return index.FileEntry{
		FileID: fileID,
		Path:   rel,
		MTime:  info.ModTime().Unix(),
		Size:   info.Size(),
		Hash64: sum,
	}
}

func writeTokenIndex(t *testing.T, root string, files []index.FileEntry) {
	t.Helper()
	if err := index.Serialize(root, files, nil, map[string][]uint32{}); err != nil {
		t.Fatalf("serialize: %v", err)
	}
}

func writeTokensConfig(t *testing.T, root string) {
	t.Helper()
	runGit(t, root, "init")
	if err := config.SaveUserConfig(store.ConfigPath(root), config.UserConfig{Profiles: []string{"ts_js"}}); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func captureTokensStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	os.Stdout = w
	readCh := make(chan []byte, 1)
	readErrCh := make(chan error, 1)
	go func() {
		data, readErr := io.ReadAll(r)
		if readErr != nil {
			readErrCh <- readErr
			return
		}
		readCh <- data
	}()

	runErr := fn()
	_ = w.Close()
	os.Stdout = old
	data := <-readCh
	_ = r.Close()
	select {
	case readErr := <-readErrCh:
		return "", readErr
	default:
	}
	return string(data), runErr
}
