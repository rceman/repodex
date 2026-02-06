package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunMemInitAndWhoamiOutput(t *testing.T) {
	root := initGitRepoForMemAppTest(t)
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = root
	}
	stateHome := filepath.Join(t.TempDir(), "state")
	t.Setenv("XDG_STATE_HOME", stateHome)

	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() { _ = os.Chdir(prev) }()
	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	initOut, err := captureStdout(t, func() error {
		return runMemInit("mem-project")
	})
	if err != nil {
		t.Fatalf("runMemInit: %v", err)
	}
	requiredInit := []string{
		"MEM INIT OK\n",
		"project: mem-project (id=",
		"root: " + realRoot + "\n",
		"scope_default: branch\n",
		"db: " + filepath.Join(stateHome, "repodex", "mem.db") + "\n",
	}
	for _, token := range requiredInit {
		if !strings.Contains(initOut, token) {
			t.Fatalf("init output missing %q\noutput:\n%s", token, initOut)
		}
	}

	whoamiOut, err := captureStdout(t, func() error {
		return runMemWhoami()
	})
	if err != nil {
		t.Fatalf("runMemWhoami: %v", err)
	}
	requiredWhoami := []string{
		"MEM WHOAMI\n",
		"root: " + realRoot + "\n",
		"worktree: " + realRoot + "\n",
		"detached: false\n",
		"scope_default: branch\n",
	}
	for _, token := range requiredWhoami {
		if !strings.Contains(whoamiOut, token) {
			t.Fatalf("whoami output missing %q\noutput:\n%s", token, whoamiOut)
		}
	}
}

func TestRunMemPathOutput(t *testing.T) {
	stateHome := filepath.Join(t.TempDir(), "state")
	t.Setenv("XDG_STATE_HOME", stateHome)

	out, err := captureStdout(t, func() error {
		return runMemPath()
	})
	if err != nil {
		t.Fatalf("runMemPath: %v", err)
	}
	expected := filepath.Join(stateHome, "repodex", "mem.db") + "\n"
	if out != expected {
		t.Fatalf("output=%q, want %q", out, expected)
	}
}

func initGitRepoForMemAppTest(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGitApp(t, root, "init")
	runGitApp(t, root, "config", "user.email", "test@example.com")
	runGitApp(t, root, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	runGitApp(t, root, "add", ".")
	runGitApp(t, root, "commit", "-m", "init")
	runGitApp(t, root, "checkout", "-b", "main")
	runGitApp(t, root, "remote", "add", "origin", "git@github.com:memkit/repodex.git")
	return root
}

func runGitApp(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}
