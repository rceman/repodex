package app

import (
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/memkit/repodex/internal/store"
	_ "modernc.org/sqlite"
)

func TestOpenStateDBWaitsForBusyLock(t *testing.T) {
	root := t.TempDir()
	dbPath := store.SQLitePath(root)
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatalf("create sqlite dir: %v", err)
	}

	locker, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open locker db: %v", err)
	}
	defer func() { _ = locker.Close() }()

	if _, err := locker.Exec("PRAGMA busy_timeout=1000"); err != nil {
		t.Fatalf("set locker busy_timeout: %v", err)
	}
	if _, err := locker.Exec("CREATE TABLE IF NOT EXISTS hold(id INTEGER PRIMARY KEY, v TEXT)"); err != nil {
		t.Fatalf("create hold table: %v", err)
	}
	tx, err := locker.Begin()
	if err != nil {
		t.Fatalf("begin locker tx: %v", err)
	}
	if _, err := tx.Exec("INSERT INTO hold(v) VALUES('x')"); err != nil {
		_ = tx.Rollback()
		t.Fatalf("insert hold row: %v", err)
	}

	release := make(chan struct{})
	go func() {
		time.Sleep(150 * time.Millisecond)
		_ = tx.Rollback()
		close(release)
	}()

	start := time.Now()
	db, err := openStateDB(root)
	<-release
	if err != nil {
		t.Fatalf("openStateDB returned busy error before retry could apply: %v", err)
	}
	defer func() { _ = db.Close() }()

	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("openStateDB returned too early, retry path likely did not apply: %v", elapsed)
	}
}

func TestIsStateSQLiteRetriable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "busy", err: errors.New("database is locked (261)"), want: true},
		{name: "eof", err: io.EOF, want: true},
		{name: "unexpected eof", err: io.ErrUnexpectedEOF, want: true},
		{name: "wrapped unexpected eof", err: errors.Join(errors.New("read failed"), io.ErrUnexpectedEOF), want: true},
		{name: "message unexpected eof", err: errors.New("unexpected EOF"), want: true},
		{name: "other", err: errors.New("permission denied"), want: false},
	}
	for _, tc := range cases {
		if got := isStateSQLiteRetriable(tc.err); got != tc.want {
			t.Fatalf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}
