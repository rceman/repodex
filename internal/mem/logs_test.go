package mem

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLogCommandAndList(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	cwd := initGitRepoForMemTest(t)
	runGitMem(t, cwd, "remote", "add", "origin", "git@github.com:memkit/repodex.git")

	ctx, err := ResolveContext(cwd)
	if err != nil {
		t.Fatalf("ResolveContext error: %v", err)
	}
	if err := InitStore(&ctx, "project-1"); err != nil {
		t.Fatalf("InitStore error: %v", err)
	}

	when := time.Date(2026, 2, 6, 18, 42, 13, 127*int(time.Millisecond), time.UTC)
	if err := LogCommand(ctx.DBPath, CommandLogWrite{
		CompletedAtUTC:  when,
		CanonicalRemote: ctx.CanonicalRemote,
		WorktreePath:    ctx.WorktreePath,
		CmdText:         "mem init",
		InputTokens:     3,
		OutputTokens:    8,
		ExitCode:        0,
		DurationMS:      11,
	}); err != nil {
		t.Fatalf("LogCommand error: %v", err)
	}

	rows, err := ListCommandLogs(ctx.DBPath, CommandLogFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListCommandLogs error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows=%d, want 1", len(rows))
	}
	if rows[0].TSUTC != "2026-02-06T18:42:13.127Z" {
		t.Fatalf("ts=%q", rows[0].TSUTC)
	}
	if !rows[0].ProjectID.Valid || !rows[0].WorktreeID.Valid {
		t.Fatalf("expected project/worktree refs to be resolved")
	}
	if rows[0].CmdText != "mem init" {
		t.Fatalf("cmd_text=%q", rows[0].CmdText)
	}
}

func TestListCommandLogsContainsAndSince(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mem.db")
	if err := LogCommand(dbPath, CommandLogWrite{
		CompletedAtUTC: time.Date(2026, 2, 6, 10, 0, 0, 0, time.UTC),
		CmdText:        "status",
		InputTokens:    1,
		OutputTokens:   1,
		ExitCode:       0,
		DurationMS:     1,
	}); err != nil {
		t.Fatalf("LogCommand status error: %v", err)
	}
	if err := LogCommand(dbPath, CommandLogWrite{
		CompletedAtUTC: time.Date(2026, 2, 6, 11, 0, 0, 0, time.UTC),
		CmdText:        "mem path",
		InputTokens:    2,
		OutputTokens:   1,
		ExitCode:       0,
		DurationMS:     1,
	}); err != nil {
		t.Fatalf("LogCommand mem path error: %v", err)
	}

	rows, err := ListCommandLogs(dbPath, CommandLogFilter{
		Limit:    10,
		SinceUTC: "2026-02-06T10:30:00.000Z",
		Contains: "mem",
	})
	if err != nil {
		t.Fatalf("ListCommandLogs error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows=%d, want 1", len(rows))
	}
	if rows[0].CmdText != "mem path" {
		t.Fatalf("cmd_text=%q, want mem path", rows[0].CmdText)
	}
}
