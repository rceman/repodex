package mem

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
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
			project_id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			canonical_remote TEXT NULL,
			default_branch TEXT NULL,
			created_at TEXT NOT NULL,
			last_seen_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS worktrees (
			worktree_id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL,
			path TEXT NOT NULL,
			created_at TEXT NOT NULL,
			last_seen_at TEXT NOT NULL,
			UNIQUE(project_id, path),
			FOREIGN KEY(project_id) REFERENCES projects(project_id)
		);`,
		`CREATE TABLE IF NOT EXISTS branches (
			branch_id TEXT PRIMARY KEY,
			worktree_id TEXT NOT NULL,
			branch_key TEXT NOT NULL,
			created_at TEXT NOT NULL,
			last_seen_at TEXT NOT NULL,
			UNIQUE(worktree_id, branch_key),
			FOREIGN KEY(worktree_id) REFERENCES worktrees(worktree_id)
		);`,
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

// ApplyMigrations is a placeholder for future schema upgrades.
func ApplyMigrations(from, to int) error {
	if from == to {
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
		return ApplyMigrations(version, schemaVersion)
	}

	return createV1Schema(db)
}

func upsertContext(db *sql.DB, ctx *Context, nameOverride string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var existingName string
	err = tx.QueryRow(`SELECT name FROM projects WHERE project_id = ?;`, ctx.ProjectID).Scan(&existingName)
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
		INSERT INTO projects(project_id, name, canonical_remote, default_branch, created_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(project_id) DO UPDATE SET
			name = excluded.name,
			canonical_remote = excluded.canonical_remote,
			default_branch = excluded.default_branch,
			last_seen_at = excluded.last_seen_at;
	`, ctx.ProjectID, ctx.ProjectName, nullable(ctx.CanonicalRemote), nullable(ctx.DefaultBranch), now, now)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		INSERT INTO worktrees(worktree_id, project_id, path, created_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(worktree_id) DO UPDATE SET
			project_id = excluded.project_id,
			path = excluded.path,
			last_seen_at = excluded.last_seen_at;
	`, ctx.WorktreeID, ctx.ProjectID, ctx.WorktreePath, now, now)
	if err != nil {
		return err
	}

	if ctx.IsGit && strings.TrimSpace(ctx.BranchKey) != "" {
		if ctx.BranchID == "" {
			ctx.BranchID = branchID(ctx.WorktreeID, ctx.BranchKey)
		}
		_, err = tx.Exec(`
			INSERT INTO branches(branch_id, worktree_id, branch_key, created_at, last_seen_at)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(branch_id) DO UPDATE SET
				worktree_id = excluded.worktree_id,
				branch_key = excluded.branch_key,
				last_seen_at = excluded.last_seen_at;
		`, ctx.BranchID, ctx.WorktreeID, ctx.BranchKey, now, now)
		if err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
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
