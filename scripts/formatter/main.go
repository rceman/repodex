// Command formatter formats changed Go files in the repository.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	baseRef := envOr("TEST_BASE_REF", "origin/main")

	root, err := repoRoot()
	if err != nil {
		fail(err)
	}
	if err := os.Chdir(root); err != nil {
		fail(err)
	}

	changed, err := changedGoFiles(baseRef)
	if err != nil {
		fail(err)
	}
	targets := existingFiles(changed)
	if len(targets) == 0 {
		fmt.Println("OK")
		return
	}
	if err := runStream("gofmt", append([]string{"-w"}, targets...)...); err != nil {
		exitWithErr(err)
	}
}

func repoRoot() (string, error) {
	out, err := runGit("rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	root := strings.TrimSpace(out)
	if root == "" {
		return "", fmt.Errorf("failed to resolve repo root")
	}
	return root, nil
}

func changedGoFiles(baseRef string) ([]string, error) {
	cmds := [][]string{
		{"diff", "--name-only", baseRef + "...HEAD", "--", "*.go"},
		{"diff", "--name-only", "--", "*.go"},
		{"diff", "--name-only", "--cached", "--", "*.go"},
		{"ls-files", "--others", "--exclude-standard", "--", "*.go"},
	}
	set := map[string]struct{}{}
	for _, args := range cmds {
		out, _ := runGit(args...)
		for _, line := range splitNonEmptyLines(out) {
			set[line] = struct{}{}
		}
	}
	return sortedKeys(set), nil
}

func existingFiles(files []string) []string {
	out := make([]string, 0, len(files))
	for _, file := range files {
		localPath := filepath.FromSlash(strings.TrimSpace(file))
		if localPath == "" {
			continue
		}
		info, err := os.Stat(localPath)
		if err != nil || info.IsDir() {
			continue
		}
		out = append(out, localPath)
	}
	sort.Strings(out)
	return out
}

func runGit(args ...string) (string, error) {
	return runCommand("git", args...)
}

func runCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			combined := string(bytes.TrimSpace(append(out, ee.Stderr...)))
			return combined, err
		}
		return "", err
	}
	return string(out), nil
}

func runStream(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func splitNonEmptyLines(s string) []string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, line)
	}
	return out
}

func sortedKeys(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func envOr(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func fail(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func exitWithErr(err error) {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		os.Exit(ee.ExitCode())
	}
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
