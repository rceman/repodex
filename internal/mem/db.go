// Package mem manages global memory context and persistence metadata.
package mem

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // Register sqlite driver.
)

const schemaVersion = 1

func openDB(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON;"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA busy_timeout=5000;"); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func createV1Schema(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY,
			canonical_remote TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			default_branch_id INTEGER NULL,
			created_at TEXT NOT NULL,
			last_seen_at TEXT NOT NULL,
			FOREIGN KEY(default_branch_id) REFERENCES branches(id)
		);`,
		`CREATE TABLE IF NOT EXISTS worktrees (
			id INTEGER PRIMARY KEY,
			project_id INTEGER NOT NULL,
			path TEXT NOT NULL,
			created_at TEXT NOT NULL,
			last_seen_at TEXT NOT NULL,
			UNIQUE(project_id, path),
			FOREIGN KEY(project_id) REFERENCES projects(id)
		);`,
		`CREATE TABLE IF NOT EXISTS branches (
			id INTEGER PRIMARY KEY,
			project_id INTEGER NOT NULL,
			worktree_id INTEGER NOT NULL,
			branch_key TEXT NOT NULL,
			created_at TEXT NOT NULL,
			last_seen_at TEXT NOT NULL,
			UNIQUE(worktree_id, branch_key),
			FOREIGN KEY(project_id) REFERENCES projects(id),
			FOREIGN KEY(worktree_id) REFERENCES worktrees(id)
		);`,
		`CREATE TRIGGER IF NOT EXISTS trg_projects_default_branch_insert
		AFTER INSERT ON projects
		WHEN NEW.default_branch_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1
			FROM branches b
			WHERE b.id = NEW.default_branch_id AND b.project_id = NEW.id
		)
		BEGIN
			SELECT RAISE(ABORT, 'default_branch_id must belong to the same project');
		END;`,
		`CREATE TRIGGER IF NOT EXISTS trg_projects_default_branch_update
		AFTER UPDATE OF default_branch_id ON projects
		WHEN NEW.default_branch_id IS NOT NULL
		AND NOT EXISTS (
			SELECT 1
			FROM branches b
			WHERE b.id = NEW.default_branch_id AND b.project_id = NEW.id
		)
		BEGIN
			SELECT RAISE(ABORT, 'default_branch_id must belong to the same project');
		END;`,
		`CREATE TABLE IF NOT EXISTS command_logs (
			id INTEGER PRIMARY KEY,
			ts_utc TEXT NOT NULL,
			project_id INTEGER NULL,
			worktree_id INTEGER NULL,
			task_id INTEGER NULL,
			cmd_text TEXT NOT NULL,
			input_tokens INTEGER NOT NULL,
			output_tokens INTEGER NOT NULL,
			exit_code INTEGER NOT NULL,
			duration_ms INTEGER NOT NULL,
			error_text TEXT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_command_logs_ts ON command_logs(ts_utc DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_command_logs_project_ts ON command_logs(project_id, ts_utc DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_command_logs_worktree_ts ON command_logs(worktree_id, ts_utc DESC);`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	if _, err := db.Exec(`INSERT OR REPLACE INTO meta(id, schema_version) VALUES (1, ?);`, schemaVersion); err != nil {
		return err
	}
	return nil
}

// ApplyMigrations upgrades schema between known versions.
func ApplyMigrations(db *sql.DB, from, to int) error {
	if from == to {
		return nil
	}
	if from == 0 && to == 1 {
		if err := createV1Schema(db); err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("no migrations available from %d to %d", from, to)
}

// EnsureSchema creates or validates mem schema.
func EnsureSchema(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS meta (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		schema_version INTEGER NOT NULL
	);`); err != nil {
		return err
	}

	var version int
	err := db.QueryRow(`SELECT schema_version FROM meta WHERE id = 1;`).Scan(&version)
	if err == sql.ErrNoRows {
		return createV1Schema(db)
	}
	if err != nil {
		return err
	}

	if version > schemaVersion {
		return fmt.Errorf("newer DB; upgrade repodex")
	}
	if version < schemaVersion {
		return ApplyMigrations(db, version, schemaVersion)
	}

	return createV1Schema(db)
}

func upsertContext(db *sql.DB, ctx *Context, nameOverride string) error {
	if !ctx.IsGit {
		return fmt.Errorf("mem requires a git repository")
	}
	if strings.TrimSpace(ctx.CanonicalRemote) == "" {
		return fmt.Errorf("mem requires a configured git remote")
	}

	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var existingName string
	err = tx.QueryRow(`SELECT name FROM projects WHERE canonical_remote = ?;`, ctx.CanonicalRemote).Scan(&existingName)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	finalName := strings.TrimSpace(nameOverride)
	if finalName == "" {
		if strings.TrimSpace(existingName) != "" {
			finalName = existingName
		} else {
			finalName = ctx.ProjectName
		}
	}
	ctx.ProjectName = finalName

	_, err = tx.Exec(`
		INSERT INTO projects(canonical_remote, name, created_at, last_seen_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(canonical_remote) DO UPDATE SET
			name = excluded.name,
			last_seen_at = excluded.last_seen_at;
	`, ctx.CanonicalRemote, ctx.ProjectName, now, now)
	if err != nil {
		return err
	}

	projectID, err := selectProjectRowID(tx, ctx.CanonicalRemote)
	if err != nil {
		return err
	}
	ctx.ProjectID = fmt.Sprintf("%d", projectID)

	_, err = tx.Exec(`
		INSERT INTO worktrees(project_id, path, created_at, last_seen_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(project_id, path) DO UPDATE SET
			last_seen_at = excluded.last_seen_at;
	`, projectID, ctx.WorktreePath, now, now)
	if err != nil {
		return err
	}

	worktreeID, err := selectWorktreeRowID(tx, projectID, ctx.WorktreePath)
	if err != nil {
		return err
	}
	ctx.WorktreeID = fmt.Sprintf("%d", worktreeID)

	if strings.TrimSpace(ctx.BranchKey) != "" {
		branchRowID, branchErr := upsertBranch(tx, projectID, worktreeID, ctx.BranchKey, now)
		if branchErr != nil {
			return branchErr
		}
		ctx.BranchID = fmt.Sprintf("%d", branchRowID)
	}

	if strings.TrimSpace(ctx.DefaultBranch) != "" {
		defaultBranchID, branchErr := upsertBranch(tx, projectID, worktreeID, ctx.DefaultBranch, now)
		if branchErr != nil {
			return branchErr
		}
		if _, err = tx.Exec(`
			UPDATE projects
			SET default_branch_id = ?, last_seen_at = ?
			WHERE id = ?;
		`, defaultBranchID, now, projectID); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func upsertBranch(tx *sql.Tx, projectID int64, worktreeID int64, branchKey string, now string) (int64, error) {
	_, err := tx.Exec(`
		INSERT INTO branches(project_id, worktree_id, branch_key, created_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(worktree_id, branch_key) DO UPDATE SET
			project_id = excluded.project_id,
			last_seen_at = excluded.last_seen_at;
	`, projectID, worktreeID, branchKey, now, now)
	if err != nil {
		return 0, err
	}
	var id int64
	if err := tx.QueryRow(`
		SELECT id
		FROM branches
		WHERE worktree_id = ? AND branch_key = ?;
	`, worktreeID, branchKey).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func selectProjectRowID(tx *sql.Tx, canonicalRemote string) (int64, error) {
	var id int64
	if err := tx.QueryRow(`
		SELECT id
		FROM projects
		WHERE canonical_remote = ?;
	`, canonicalRemote).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func selectWorktreeRowID(tx *sql.Tx, projectID int64, path string) (int64, error) {
	var id int64
	if err := tx.QueryRow(`
		SELECT id
		FROM worktrees
		WHERE project_id = ? AND path = ?;
	`, projectID, path).Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func nullable(v string) any {
	trimmed := strings.TrimSpace(v)
	if trimmed == "" {
		return nil
	}
	return trimmed
}

// InitStore ensures schema exists and upserts the provided context.
func InitStore(ctx *Context, nameOverride string) error {
	db, err := openDB(ctx.DBPath)
	if err != nil {
		return err
	}
	defer func() {
		_ = db.Close()
	}()
	if err := EnsureSchema(db); err != nil {
		return err
	}
	return upsertContext(db, ctx, nameOverride)
}
