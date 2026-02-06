package mem

import (
	"database/sql"
	"strings"
	"time"
)

const commandLogRetentionLimit = 50000

// CommandLogWrite is the input payload for persisting one command execution.
type CommandLogWrite struct {
	CompletedAtUTC  time.Time
	CanonicalRemote string
	WorktreePath    string
	TaskID          *int64
	CmdText         string
	InputTokens     int
	OutputTokens    int
	ExitCode        int
	DurationMS      int64
	ErrorText       string
}

// CommandLogFilter defines query filters for listing command logs.
type CommandLogFilter struct {
	Limit    int
	SinceUTC string
	Contains string
}

// CommandLogRecord represents one persisted command log row.
type CommandLogRecord struct {
	ID           int64
	TSUTC        string
	ProjectID    sql.NullInt64
	WorktreeID   sql.NullInt64
	TaskID       sql.NullInt64
	CmdText      string
	InputTokens  int
	OutputTokens int
	ExitCode     int
	DurationMS   int64
	ErrorText    sql.NullString
}

// LogCommand writes one command execution record to the mem database.
func LogCommand(dbPath string, row CommandLogWrite) error {
	db, err := openDB(dbPath)
	if err != nil {
		return err
	}
	defer func() {
		_ = db.Close()
	}()
	if err := EnsureSchema(db); err != nil {
		return err
	}

	projectID, err := lookupProjectID(db, row.CanonicalRemote)
	if err != nil {
		return err
	}
	worktreeID, err := lookupWorktreeID(db, projectID, row.WorktreePath)
	if err != nil {
		return err
	}

	completedAt := row.CompletedAtUTC.UTC()
	tsUTC := completedAt.Format("2006-01-02T15:04:05.000Z")
	if _, err := db.Exec(`
		INSERT INTO command_logs(
			ts_utc, project_id, worktree_id, task_id, cmd_text, input_tokens, output_tokens, exit_code, duration_ms, error_text
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
	`, tsUTC, projectID, worktreeID, nullableInt64(row.TaskID), strings.TrimSpace(row.CmdText), row.InputTokens, row.OutputTokens, row.ExitCode, row.DurationMS, nullable(row.ErrorText)); err != nil {
		return err
	}

	_, err = db.Exec(`
		DELETE FROM command_logs
		WHERE id IN (
			SELECT id FROM command_logs
			ORDER BY id ASC
			LIMIT (SELECT MAX(COUNT(*) - ?, 0) FROM command_logs)
		);
	`, commandLogRetentionLimit)
	return err
}

// ListCommandLogs returns command log rows in descending id order.
func ListCommandLogs(dbPath string, filter CommandLogFilter) ([]CommandLogRecord, error) {
	db, err := openDB(dbPath)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = db.Close()
	}()
	if err := EnsureSchema(db); err != nil {
		return nil, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}

	where := make([]string, 0, 2)
	args := make([]any, 0, 3)
	if strings.TrimSpace(filter.SinceUTC) != "" {
		where = append(where, "ts_utc >= ?")
		args = append(args, strings.TrimSpace(filter.SinceUTC))
	}
	if strings.TrimSpace(filter.Contains) != "" {
		where = append(where, "cmd_text LIKE ?")
		args = append(args, "%"+filter.Contains+"%")
	}
	query := `
		SELECT id, ts_utc, project_id, worktree_id, task_id, cmd_text, input_tokens, output_tokens, exit_code, duration_ms, error_text
		FROM command_logs
	`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY id DESC LIMIT ?"
	args = append(args, limit)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	out := make([]CommandLogRecord, 0, limit)
	for rows.Next() {
		var rec CommandLogRecord
		if err := rows.Scan(
			&rec.ID, &rec.TSUTC, &rec.ProjectID, &rec.WorktreeID, &rec.TaskID, &rec.CmdText,
			&rec.InputTokens, &rec.OutputTokens, &rec.ExitCode, &rec.DurationMS, &rec.ErrorText,
		); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func lookupProjectID(db *sql.DB, canonicalRemote string) (any, error) {
	trimmed := strings.TrimSpace(canonicalRemote)
	if trimmed == "" {
		return nil, nil
	}
	var id int64
	err := db.QueryRow(`SELECT id FROM projects WHERE canonical_remote = ?;`, trimmed).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return id, nil
}

func lookupWorktreeID(db *sql.DB, projectID any, worktreePath string) (any, error) {
	pid, ok := projectID.(int64)
	if !ok {
		return nil, nil
	}
	path := strings.TrimSpace(worktreePath)
	if path == "" {
		return nil, nil
	}
	var id int64
	err := db.QueryRow(`
		SELECT id
		FROM worktrees
		WHERE project_id = ? AND path = ?;
	`, pid, path).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return id, nil
}

func nullableInt64(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}
