package mem

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectDefaultBranchOrdering(t *testing.T) {
	t.Run("origin head wins", func(t *testing.T) {
		root := initGitRepoForMemTest(t)
		runGitMem(t, root, "update-ref", "refs/remotes/origin/main", "HEAD")
		runGitMem(t, root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
		runGitMem(t, root, "config", "init.defaultBranch", "master")
		checkoutBranchMem(t, root, "master")

		got := detectDefaultBranch(root)
		if got != "main" {
			t.Fatalf("default branch=%q, want main", got)
		}
	})

	t.Run("init default branch fallback", func(t *testing.T) {
		root := initGitRepoForMemTest(t)
		checkoutBranchMem(t, root, "feature/mem")
		runGitMem(t, root, "config", "init.defaultBranch", "main")

		got := detectDefaultBranch(root)
		if got != "main" {
			t.Fatalf("default branch=%q, want main", got)
		}
	})

	t.Run("local main fallback", func(t *testing.T) {
		root := initGitRepoForMemTest(t)
		runGitMem(t, root, "config", "init.defaultBranch", "")
		checkoutBranchMem(t, root, "main")

		got := detectDefaultBranch(root)
		if got != "main" {
			t.Fatalf("default branch=%q, want main", got)
		}
	})

	t.Run("local master fallback", func(t *testing.T) {
		root := initGitRepoForMemTest(t)
		runGitMem(t, root, "config", "init.defaultBranch", "")
		checkoutBranchMem(t, root, "master")

		got := detectDefaultBranch(root)
		if got != "master" {
			t.Fatalf("default branch=%q, want master", got)
		}
	})
}

func TestResolveContextDetachedScopeDefaultProject(t *testing.T) {
	root := initGitRepoForMemTest(t)
	runGitMem(t, root, "checkout", "-b", "feature/mem")
	head := strings.TrimSpace(runGitMem(t, root, "rev-parse", "HEAD"))
	runGitMem(t, root, "checkout", head)

	ctx, err := ResolveContext(root)
	if err != nil {
		t.Fatalf("ResolveContext error: %v", err)
	}
	if !ctx.IsDetached {
		t.Fatalf("expected detached context")
	}
	if !strings.HasPrefix(ctx.BranchKey, "detached:") {
		t.Fatalf("BranchKey=%q, want detached:*", ctx.BranchKey)
	}
	if ctx.DefaultWriteScope != "project" {
		t.Fatalf("DefaultWriteScope=%q, want project", ctx.DefaultWriteScope)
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

func checkoutBranchMem(t *testing.T, root string, name string) {
	t.Helper()
	cmd := exec.Command("git", "-C", root, "checkout", "-b", name)
	if out, err := cmd.CombinedOutput(); err == nil {
		_ = out
		return
	}
	runGitMem(t, root, "checkout", name)
}
