package mem

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectGitContextOnBranch(t *testing.T) {
	root := initGitRepoForMemTest(t)
	runGitMem(t, root, "remote", "add", "origin", "git@github.com:memkit/repodex.git")
	runGitMem(t, root, "checkout", "-b", "main")

	ctx, err := detectGitContext(root)
	if err != nil {
		t.Fatalf("detectGitContext error: %v", err)
	}
	if !ctx.IsGit {
		t.Fatalf("expected git repo")
	}
	if ctx.CurrentBranch != "main" {
		t.Fatalf("CurrentBranch=%q, want main", ctx.CurrentBranch)
	}
	if ctx.BranchKey != "main" {
		t.Fatalf("BranchKey=%q, want main", ctx.BranchKey)
	}
	if ctx.IsDetached {
		t.Fatalf("expected non-detached head")
	}
	if ctx.CanonicalRemote != "github.com/memkit/repodex" {
		t.Fatalf("CanonicalRemote=%q", ctx.CanonicalRemote)
	}
}

func TestDetectGitContextDetached(t *testing.T) {
	root := initGitRepoForMemTest(t)
	runGitMem(t, root, "checkout", "-b", "feature/mem")
	head := strings.TrimSpace(runGitMem(t, root, "rev-parse", "HEAD"))
	runGitMem(t, root, "checkout", head)

	ctx, err := detectGitContext(root)
	if err != nil {
		t.Fatalf("detectGitContext error: %v", err)
	}
	if !ctx.IsDetached {
		t.Fatalf("expected detached head")
	}
	if ctx.CurrentBranch != "" {
		t.Fatalf("CurrentBranch=%q, want empty", ctx.CurrentBranch)
	}
	if !strings.HasPrefix(ctx.BranchKey, "detached:") {
		t.Fatalf("BranchKey=%q, want detached:*", ctx.BranchKey)
	}
}

func initGitRepoForMemTest(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGitMem(t, root, "init")
	runGitMem(t, root, "config", "user.email", "test@example.com")
	runGitMem(t, root, "config", "user.name", "Test User")
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	runGitMem(t, root, "add", ".")
	runGitMem(t, root, "commit", "-m", "init")
	return root
}

func runGitMem(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return string(out)
}
