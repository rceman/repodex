package app

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestRunWritesCommandLogSuccessAndFailure(t *testing.T) {
	stateHome := filepath.Join(t.TempDir(), "state")
	t.Setenv("XDG_STATE_HOME", stateHome)

	root := initGitRepoForMemAppTest(t)
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() { _ = os.Chdir(prev) }()
	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	if code := Run([]string{"version"}); code != 0 {
		t.Fatalf("Run(version) exit=%d, want 0", code)
	}
	if code := Run([]string{"mem", "whomai"}); code == 0 {
		t.Fatalf("Run(mem whomai) expected non-zero")
	}

	dbPath := filepath.Join(stateHome, "repodex", "mem.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() {
		_ = db.Close()
	}()

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM command_logs`).Scan(&count); err != nil {
		t.Fatalf("count logs: %v", err)
	}
	if count < 2 {
		t.Fatalf("count=%d, want >=2", count)
	}

	var cmdText string
	var exitCode int
	var durationMS int64
	var inputTokens int
	var outputTokens int
	if err := db.QueryRow(`
		SELECT cmd_text, exit_code, duration_ms, input_tokens, output_tokens
		FROM command_logs
		WHERE cmd_text = 'version'
		ORDER BY id DESC
		LIMIT 1
	`).Scan(&cmdText, &exitCode, &durationMS, &inputTokens, &outputTokens); err != nil {
		t.Fatalf("query version log: %v", err)
	}
	if cmdText != "version" || exitCode != 0 {
		t.Fatalf("unexpected version log: cmd=%q exit=%d", cmdText, exitCode)
	}
	if durationMS < 0 {
		t.Fatalf("duration_ms=%d", durationMS)
	}
	if inputTokens <= 0 {
		t.Fatalf("input_tokens=%d, want > 0", inputTokens)
	}
	if outputTokens <= 0 {
		t.Fatalf("output_tokens=%d, want > 0", outputTokens)
	}
}

func TestRunMemLogsOutput(t *testing.T) {
	stateHome := filepath.Join(t.TempDir(), "state")
	t.Setenv("XDG_STATE_HOME", stateHome)

	root := initGitRepoForMemAppTest(t)
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() { _ = os.Chdir(prev) }()
	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	if code := Run([]string{"version"}); code != 0 {
		t.Fatalf("Run(version) exit=%d, want 0", code)
	}

	out, err := captureStdout(t, func() error {
		if code := Run([]string{"mem", "logs", "--limit", "1", "--contains", "version"}); code != 0 {
			t.Fatalf("Run(mem logs) exit=%d, want 0", code)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("capture stdout: %v", err)
	}
	if !strings.Contains(out, `cmd="repodex version"`) {
		t.Fatalf("missing command text in output:\n%s", out)
	}
	if !strings.Contains(out, "exit=0") || !strings.Contains(out, "project=") || !strings.Contains(out, "worktree_ref=") {
		t.Fatalf("unexpected output:\n%s", out)
	}
}

func TestRunMemLogsRejectsInvalidSince(t *testing.T) {
	stateHome := filepath.Join(t.TempDir(), "state")
	t.Setenv("XDG_STATE_HOME", stateHome)

	root := initGitRepoForMemAppTest(t)
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() { _ = os.Chdir(prev) }()
	if err := os.Chdir(root); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	if code := Run([]string{"mem", "logs", "--since", "bad"}); code == 0 {
		t.Fatalf("expected non-zero exit for invalid --since")
	}
}
