package mem

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestInitStoreKeepsExistingNameWithoutOverride(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	cwd := t.TempDir()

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
	if err := db.QueryRow("SELECT name FROM projects WHERE project_id = ?", ctx.ProjectID).Scan(&got); err != nil {
		t.Fatalf("query name: %v", err)
	}
	if got != "first-name" {
		t.Fatalf("name=%q, want first-name", got)
	}
}
