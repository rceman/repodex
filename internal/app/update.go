package app

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/memkit/repodex/internal/buildinfo"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func runUpdate(repoRoot string) error {
	info := buildinfo.Read()
	if err := updateRepodexBinary(info.SourceRoot); err != nil {
		return err
	}
	return runIndexSync(repoRoot)
}

func updateRepodexBinary(sourceRoot string) error {
	if strings.TrimSpace(sourceRoot) == "" {
		_, _ = fmt.Fprintln(os.Stderr, "warning: repodex build source path is unknown; run `make install` in the repodex repo to enable updates")
		return nil
	}
	if err := warnIfSourceBehind(sourceRoot); err != nil {
		return err
	}
	shouldInstall, err := shouldRunGoInstall(sourceRoot)
	if err != nil {
		return err
	}
	if !shouldInstall {
		_, _ = fmt.Fprintln(os.Stderr, "warning: repodex build source does not look like the repodex repo; skipping update")
		return nil
	}
	if err := runGoInstall(sourceRoot); err != nil {
		return err
	}
	return nil
}

func warnIfSourceBehind(sourceRoot string) error {
	if !hasGit() {
		return nil
	}
	if ok, err := isGitRepo(sourceRoot); err != nil || !ok {
		return err
	}
	_ = gitFetchQuiet(sourceRoot)
	remoteRef := defaultRemoteRef(sourceRoot)
	if remoteRef == "" {
		return nil
	}
	count, err := gitAheadCount(sourceRoot, "HEAD", remoteRef)
	if err != nil {
		return err
	}
	if count > 0 {
		_, _ = fmt.Fprintf(os.Stderr, "warning: repodex source is behind %s by %d commits; pull before update\n", remoteRef, count)
	}
	return nil
}

func hasGit() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

func shouldRunGoInstall(root string) (bool, error) {
	goModPath := filepath.Join(root, "go.mod")
	hasGoMod, err := fileExistsOk(goModPath)
	if err != nil || !hasGoMod {
		return false, err
	}
	f, err := os.Open(goModPath)
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		return line == "module github.com/memkit/repodex", nil
	}
	if err := scanner.Err(); err != nil {
		return false, err
	}
	return false, nil
}

func runGoInstall(root string) error {
	scriptPath := filepath.Join(root, "scripts", "install.go")
	if ok, err := fileExistsOk(scriptPath); err != nil {
		return err
	} else if !ok {
		return fmt.Errorf("install helper not found: %s", scriptPath)
	}
	cmd := exec.Command("go", "run", "./scripts/install.go")
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go install failed: %w", err)
	}
	return nil
}

func isGitRepo(root string) (bool, error) {
	cmd := exec.Command("git", "-C", root, "rev-parse", "--git-dir")
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if ok := errors.As(err, &exitErr); ok {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func gitFetchQuiet(root string) error {
	cmd := exec.Command("git", "-C", root, "fetch", "--quiet", "--prune")
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if ok := errors.As(err, &exitErr); ok {
			return nil
		}
		return err
	}
	return nil
}

func defaultRemoteRef(root string) string {
	out, err := exec.Command("git", "-C", root, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD").Output()
	if err == nil {
		ref := strings.TrimSpace(string(out))
		if ref != "" {
			return ref
		}
	}
	return "origin/main"
}

func gitAheadCount(root string, local string, remote string) (int, error) {
	out, err := exec.Command("git", "-C", root, "rev-list", "--count", local+".."+remote).Output()
	if err != nil {
		return 0, err
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return 0, nil
	}
	count, err := strconv.Atoi(text)
	if err != nil {
		return 0, err
	}
	return count, nil
}
