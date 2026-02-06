package mem

import (
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/memkit/repodex/internal/gitx"
)

type gitInfo struct {
	RepoRoot        string
	WorktreePath    string
	CanonicalRemote string
	DefaultBranch   string
	CurrentBranch   string
	BranchKey       string
	IsDetached      bool
	IsGit           bool
}

func detectGitContext(cwd string) (gitInfo, error) {
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return gitInfo{}, err
	}
	resolvedPath, err := filepath.EvalSymlinks(abs)
	if err != nil {
		resolvedPath = abs
	}

	isRepo, err := gitx.IsRepo(resolvedPath)
	if err != nil {
		return gitInfo{}, err
	}
	if !isRepo {
		return gitInfo{
			RepoRoot:     resolvedPath,
			WorktreePath: resolvedPath,
			BranchKey:    "",
			IsGit:        false,
		}, nil
	}

	root, err := gitx.TopLevel(resolvedPath)
	if err != nil {
		return gitInfo{}, err
	}
	worktree, err := filepath.EvalSymlinks(root)
	if err != nil {
		worktree = root
	}

	remote := normalizeRemoteURL(primaryRemoteURL(root))
	defaultBranch := detectDefaultBranch(root)
	current, detached := detectCurrentBranch(root)
	branchKey := current
	if detached {
		shortSHA := strings.TrimSpace(gitOutput(root, "rev-parse", "--short", "HEAD"))
		if shortSHA != "" {
			branchKey = "detached:" + shortSHA
		}
	}

	return gitInfo{
		RepoRoot:        root,
		WorktreePath:    worktree,
		CanonicalRemote: remote,
		DefaultBranch:   defaultBranch,
		CurrentBranch:   current,
		BranchKey:       branchKey,
		IsDetached:      detached,
		IsGit:           true,
	}, nil
}

func primaryRemoteURL(root string) string {
	remotes := splitLines(gitOutput(root, "remote"))
	if len(remotes) == 0 {
		return ""
	}
	sort.Strings(remotes)
	candidates := make([]string, 0, len(remotes))
	for _, remote := range remotes {
		if remote == "origin" {
			candidates = append([]string{"origin"}, candidates...)
		} else {
			candidates = append(candidates, remote)
		}
	}
	for _, remote := range candidates {
		url := strings.TrimSpace(gitOutput(root, "remote", "get-url", remote))
		if url != "" {
			return url
		}
	}
	return ""
}

func detectDefaultBranch(root string) string {
	originHead := strings.TrimSpace(gitOutput(root, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"))
	if strings.HasPrefix(originHead, "origin/") {
		branch := strings.TrimPrefix(originHead, "origin/")
		if branch != "" {
			return branch
		}
	}
	initDefault := strings.TrimSpace(gitOutput(root, "config", "--get", "init.defaultBranch"))
	if initDefault != "" {
		return initDefault
	}

	candidates := []string{"main", "master", "trunk", "develop"}
	for _, name := range candidates {
		if gitExitOK(root, "show-ref", "--verify", "--quiet", "refs/heads/"+name) {
			return name
		}
	}
	for _, name := range candidates {
		if gitExitOK(root, "show-ref", "--verify", "--quiet", "refs/remotes/origin/"+name) {
			return name
		}
	}
	return ""
}

func detectCurrentBranch(root string) (string, bool) {
	current := strings.TrimSpace(gitOutput(root, "symbolic-ref", "--quiet", "--short", "HEAD"))
	if current != "" {
		return current, false
	}
	if gitExitOK(root, "rev-parse", "--verify", "--quiet", "HEAD") {
		return "", true
	}
	return "", false
}

func gitOutput(root string, args ...string) string {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func gitExitOK(root string, args ...string) bool {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	return cmd.Run() == nil
}

func splitLines(s string) []string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}
