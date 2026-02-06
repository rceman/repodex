package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func main() {
	full := flag.Bool("full", false, "run full test suite")
	flag.Parse()

	testFull := *full || envBool("TEST_FULL", false)
	testBaseRef := envOr("TEST_BASE_REF", "origin/main")
	testP := envInt("TEST_P", 2)
	testGomaxprocs := envInt("TEST_GOMAXPROCS", 4)
	goTelemetry := envOr("GOTELEMETRY", "off")
	goTelemetryDir := envOr("GOTELEMETRYDIR", "")
	goCache := envOr("GOCACHE", "")
	rawOutput := envBool("RAW_TEST_OUTPUT", false)

	packages := make([]string, 0, 32)
	if !testFull {
		changed, err := changedGoFiles(testBaseRef)
		if err != nil {
			fail(err)
		}
		packages, err = impactedPackages(changed)
		if err != nil {
			fail(err)
		}
	}
	if testFull {
		packages = []string{"./..."}
	}

	if len(packages) == 0 {
		fmt.Println("OK")
		return
	}

	testArgs := append([]string{"test"}, packages...)
	testArgs = append(testArgs, "-count=1", "-timeout=60s", "-p", strconv.Itoa(testP))
	cmd := exec.Command("go", testArgs...)
	cmd.Env = append(os.Environ(),
		"GOTELEMETRY="+goTelemetry,
		"GOTELEMETRYDIR="+goTelemetryDir,
		"GOCACHE="+goCache,
		"GOMAXPROCS="+strconv.Itoa(testGomaxprocs),
	)
	out, err := cmd.CombinedOutput()
	if err == nil {
		fmt.Println("OK")
		return
	}

	if rawOutput {
		fmt.Print(string(out))
		exitWithErr(err)
	}

	filtered, ok := filterFailureOutput(string(out))
	if ok {
		fmt.Print(filtered)
	} else {
		fmt.Print(string(out))
	}
	exitWithErr(err)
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
	files := make([]string, 0, len(set))
	for file := range set {
		files = append(files, file)
	}
	sort.Strings(files)
	return files, nil
}

func impactedPackages(changedFiles []string) ([]string, error) {
	if len(changedFiles) == 0 {
		return nil, nil
	}

	dirSet := map[string]struct{}{}
	for _, file := range changedFiles {
		dirSet[filepath.Dir(file)] = struct{}{}
	}
	dirs := make([]string, 0, len(dirSet))
	for dir := range dirSet {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	changedPkgSet := map[string]struct{}{}
	for _, dir := range dirs {
		pkg, err := runGo("list", "./"+filepath.ToSlash(dir))
		if err != nil {
			continue
		}
		trimmed := strings.TrimSpace(pkg)
		if trimmed != "" {
			changedPkgSet[trimmed] = struct{}{}
		}
	}
	if len(changedPkgSet) == 0 {
		return nil, nil
	}

	allPkgsRaw, err := runGo("list", "./...")
	if err != nil {
		return nil, nil
	}
	allPkgs := splitNonEmptyLines(allPkgsRaw)
	if len(allPkgs) == 0 {
		return nil, nil
	}
	allSet := make(map[string]struct{}, len(allPkgs))
	for _, pkg := range allPkgs {
		allSet[pkg] = struct{}{}
	}

	depsRaw, err := runGo("list", "-deps", "-f", "{{.ImportPath}} {{join .Deps \" \"}}", "./...")
	if err != nil {
		return sortedKeys(changedPkgSet), nil
	}
	rev := map[string][]string{}
	for _, line := range splitNonEmptyLines(depsRaw) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		pkg := fields[0]
		for _, dep := range fields[1:] {
			rev[dep] = append(rev[dep], pkg)
		}
	}

	want := make(map[string]struct{}, len(changedPkgSet))
	queue := make([]string, 0, len(changedPkgSet))
	for pkg := range changedPkgSet {
		want[pkg] = struct{}{}
		queue = append(queue, pkg)
	}

	for i := 0; i < len(queue); i++ {
		cur := queue[i]
		for _, dep := range rev[cur] {
			if _, ok := allSet[dep]; !ok {
				continue
			}
			if _, seen := want[dep]; seen {
				continue
			}
			want[dep] = struct{}{}
			queue = append(queue, dep)
		}
	}

	return sortedKeys(want), nil
}

func filterFailureOutput(out string) (string, bool) {
	var b strings.Builder
	inBlock := false
	printed := false
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "# "):
			b.WriteString(line + "\n")
			inBlock = true
			printed = true
		case strings.HasPrefix(line, "--- FAIL: "):
			b.WriteString(line + "\n")
			inBlock = true
			printed = true
		case strings.HasPrefix(line, "panic: "):
			b.WriteString(line + "\n")
			inBlock = true
			printed = true
		case strings.HasPrefix(line, "fatal error: "):
			b.WriteString(line + "\n")
			inBlock = true
			printed = true
		case strings.HasPrefix(line, "go: "):
			b.WriteString(line + "\n")
			printed = true
		case isExitStatusLine(line):
			b.WriteString(line + "\n")
			printed = true
		case isFailLine(line):
			b.WriteString(line + "\n")
			inBlock = false
			printed = true
		default:
			if inBlock {
				b.WriteString(line + "\n")
				printed = true
			}
		}
	}
	return b.String(), printed
}

func isExitStatusLine(line string) bool {
	if !strings.HasPrefix(line, "exit status ") {
		return false
	}
	_, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "exit status ")))
	return err == nil
}

func isFailLine(line string) bool {
	if line == "FAIL" {
		return true
	}
	return strings.HasPrefix(line, "FAIL ")
}

func runGit(args ...string) (string, error) {
	return runCommand("git", args...)
}

func runGo(args ...string) (string, error) {
	return runCommand("go", args...)
}

func runCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			// Return stderr + stdout for diagnostics but keep caller control.
			combined := string(bytes.TrimSpace(append(out, ee.Stderr...)))
			return combined, err
		}
		return "", err
	}
	return string(out), nil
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

func envInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if raw == "" {
		return fallback
	}
	switch raw {
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		return fallback
	}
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
	os.Exit(1)
}
