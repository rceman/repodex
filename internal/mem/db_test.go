package mem

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestInitStoreKeepsExistingNameWithoutOverride(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	cwd := initGitRepoForMemTest(t)
	runGitMem(t, cwd, "remote", "add", "origin", "git@github.com:memkit/repodex.git")

	ctx, err := ResolveContext(cwd)
	if err != nil {
		t.Fatalf("ResolveContext error: %v", err)
	}
	if err := InitStore(&ctx, "first-name"); err != nil {
		t.Fatalf("InitStore first error: %v", err)
	}

	ctx2, err := ResolveContext(cwd)
	if err != nil {
		t.Fatalf("ResolveContext second error: %v", err)
	}
	if err := InitStore(&ctx2, ""); err != nil {
		t.Fatalf("InitStore second error: %v", err)
	}

	db, err := sql.Open("sqlite", ctx.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Fatalf("close db: %v", closeErr)
		}
	}()

	var got string
	if err := db.QueryRow("SELECT name FROM projects WHERE canonical_remote = ?", ctx.CanonicalRemote).Scan(&got); err != nil {
		t.Fatalf("query name: %v", err)
	}
	if got != "first-name" {
		t.Fatalf("name=%q, want first-name", got)
	}
}

func TestEnsureSchemaFreshAndIdempotent(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mem.db")
	db, err := openDB(dbPath)
	if err != nil {
		t.Fatalf("openDB error: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Fatalf("close db: %v", closeErr)
		}
	}()

	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema fresh error: %v", err)
	}
	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema idempotent error: %v", err)
	}

	var version int
	if err := db.QueryRow("SELECT schema_version FROM meta WHERE id = 1").Scan(&version); err != nil {
		t.Fatalf("query version: %v", err)
	}
	if version != 1 {
		t.Fatalf("schema_version=%d, want 1", version)
	}
}

func TestEnsureSchemaNewerDBError(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mem.db")
	db, err := openDB(dbPath)
	if err != nil {
		t.Fatalf("openDB error: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Fatalf("close db: %v", closeErr)
		}
	}()

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS meta (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		schema_version INTEGER NOT NULL
	);`); err != nil {
		t.Fatalf("create meta: %v", err)
	}
	if _, err := db.Exec(`INSERT OR REPLACE INTO meta(id, schema_version) VALUES (1, 999);`); err != nil {
		t.Fatalf("seed meta: %v", err)
	}

	err = EnsureSchema(db)
	if err == nil {
		t.Fatalf("expected newer-db error")
	}
	if !strings.Contains(err.Error(), "newer DB; upgrade repodex") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOpenDBSetsPragmas(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mem.db")
	db, err := openDB(dbPath)
	if err != nil {
		t.Fatalf("openDB error: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Fatalf("close db: %v", closeErr)
		}
	}()

	var busyTimeout int
	if err := db.QueryRow("PRAGMA busy_timeout;").Scan(&busyTimeout); err != nil {
		t.Fatalf("pragma busy_timeout: %v", err)
	}
	if busyTimeout != 5000 {
		t.Fatalf("busy_timeout=%d, want 5000", busyTimeout)
	}

	var foreignKeys int
	if err := db.QueryRow("PRAGMA foreign_keys;").Scan(&foreignKeys); err != nil {
		t.Fatalf("pragma foreign_keys: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys=%d, want 1", foreignKeys)
	}

	var journalMode string
	if err := db.QueryRow("PRAGMA journal_mode;").Scan(&journalMode); err != nil {
		t.Fatalf("pragma journal_mode: %v", err)
	}
	if strings.ToLower(strings.TrimSpace(journalMode)) != "wal" {
		t.Fatalf("journal_mode=%q, want wal", journalMode)
	}
}

func TestEnsureSchemaUsesIntegerPrimaryKeys(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mem.db")
	db, err := openDB(dbPath)
	if err != nil {
		t.Fatalf("openDB error: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Fatalf("close db: %v", closeErr)
		}
	}()
	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema error: %v", err)
	}

	assertHasColumn := func(table string, column string) {
		t.Helper()
		rows, qErr := db.Query("PRAGMA table_info(" + table + ");")
		if qErr != nil {
			t.Fatalf("pragma table_info(%s): %v", table, qErr)
		}
		defer func() {
			_ = rows.Close()
		}()
		found := false
		for rows.Next() {
			var cid int
			var name string
			var ctype string
			var notnull int
			var dflt sql.NullString
			var pk int
			if scanErr := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); scanErr != nil {
				t.Fatalf("scan table_info(%s): %v", table, scanErr)
			}
			if name == column {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("column %s missing from %s", column, table)
		}
	}

	assertMissingColumn := func(table string, column string) {
		t.Helper()
		rows, qErr := db.Query("PRAGMA table_info(" + table + ");")
		if qErr != nil {
			t.Fatalf("pragma table_info(%s): %v", table, qErr)
		}
		defer func() {
			_ = rows.Close()
		}()
		for rows.Next() {
			var cid int
			var name string
			var ctype string
			var notnull int
			var dflt sql.NullString
			var pk int
			if scanErr := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); scanErr != nil {
				t.Fatalf("scan table_info(%s): %v", table, scanErr)
			}
			if name == column {
				t.Fatalf("column %s unexpectedly present in %s", column, table)
			}
		}
	}

	assertHasColumn("projects", "id")
	assertHasColumn("worktrees", "id")
	assertHasColumn("branches", "id")
	assertHasColumn("projects", "default_branch_id")
	assertMissingColumn("projects", "project_id")
	assertMissingColumn("worktrees", "worktree_id")
	assertMissingColumn("branches", "branch_id")
}

func TestEnsureSchemaMigratesFromVersionZero(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mem.db")
	db, err := openDB(dbPath)
	if err != nil {
		t.Fatalf("openDB error: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Fatalf("close db: %v", closeErr)
		}
	}()
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS meta (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		schema_version INTEGER NOT NULL
	);`); err != nil {
		t.Fatalf("create meta: %v", err)
	}
	if _, err := db.Exec(`INSERT OR REPLACE INTO meta(id, schema_version) VALUES (1, 0);`); err != nil {
		t.Fatalf("seed meta: %v", err)
	}
	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema migration error: %v", err)
	}
	var version int
	if err := db.QueryRow("SELECT schema_version FROM meta WHERE id = 1").Scan(&version); err != nil {
		t.Fatalf("query version: %v", err)
	}
	if version != 1 {
		t.Fatalf("schema_version=%d, want 1", version)
	}
}

func TestProjectsDefaultBranchMustBelongToSameProject(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "mem.db")
	db, err := openDB(dbPath)
	if err != nil {
		t.Fatalf("openDB error: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Fatalf("close db: %v", closeErr)
		}
	}()
	if err := EnsureSchema(db); err != nil {
		t.Fatalf("EnsureSchema error: %v", err)
	}

	now := "2026-02-07T00:00:00Z"
	if _, err := db.Exec(`INSERT INTO projects(canonical_remote, name, created_at, last_seen_at) VALUES
		('github.com/acme/p1', 'p1', ?, ?),
		('github.com/acme/p2', 'p2', ?, ?);`, now, now, now, now); err != nil {
		t.Fatalf("insert projects: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO worktrees(project_id, path, created_at, last_seen_at) VALUES
		(1, '/tmp/p1', ?, ?),
		(2, '/tmp/p2', ?, ?);`, now, now, now, now); err != nil {
		t.Fatalf("insert worktrees: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO branches(project_id, worktree_id, branch_key, created_at, last_seen_at) VALUES
		(2, 2, 'main', ?, ?);`, now, now); err != nil {
		t.Fatalf("insert branch: %v", err)
	}

	if _, err := db.Exec(`UPDATE projects SET default_branch_id = 1 WHERE id = 1;`); err == nil {
		t.Fatalf("expected integrity error for cross-project default_branch_id")
	}
}
