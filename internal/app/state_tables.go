package app

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/memkit/repodex/internal/store"
	// Register the sqlite driver used by state table helpers.
	_ "modernc.org/sqlite"
)

const (
	stateSQLiteBusyTimeoutMS = 5000
	stateSQLiteMaxRetries    = 20
)

func openStateDB(root string) (*sql.DB, error) {
	dbPath := store.SQLitePath(root)
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := withStateSQLiteRetry(func() error {
		if _, err := db.Exec("PRAGMA busy_timeout=" + strconv.Itoa(stateSQLiteBusyTimeoutMS)); err != nil {
			return err
		}
		if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
			return err
		}
		if _, err := db.Exec("PRAGMA synchronous=NORMAL"); err != nil {
			return err
		}
		return ensureStateTables(db)
	}); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func withStateSQLiteRetry(fn func() error) error {
	for attempt := 0; attempt < stateSQLiteMaxRetries; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}
		if isStateSQLiteRetriable(err) {
			time.Sleep(time.Duration(attempt+1) * 4 * time.Millisecond)
			continue
		}
		return err
	}
	return errors.New("sqlite busy timeout exceeded")
}

func isStateSQLiteRetriable(err error) bool {
	return isStateSQLiteBusy(err) || isStateSQLiteTransientEOF(err)
}

func isStateSQLiteBusy(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToUpper(err.Error())
	return strings.Contains(msg, "SQLITE_BUSY") || strings.Contains(msg, "DATABASE IS LOCKED")
}

func isStateSQLiteTransientEOF(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	msg := strings.ToUpper(err.Error())
	return strings.Contains(msg, "UNEXPECTED EOF")
}

func ensureStateTables(db *sql.DB) error {
	stmts := []string{
		"CREATE TABLE IF NOT EXISTS popularity_meta (" +
			"k TEXT PRIMARY KEY, " +
			"v_text TEXT NOT NULL DEFAULT '', " +
			"v_int INTEGER NOT NULL DEFAULT 0" +
			")",
		"CREATE TABLE IF NOT EXISTS popularity_scores (" +
			"path TEXT PRIMARY KEY, " +
			"score INTEGER NOT NULL" +
			")",
		"CREATE TABLE IF NOT EXISTS hot_meta (" +
			"k TEXT PRIMARY KEY, " +
			"v_int INTEGER NOT NULL DEFAULT 0" +
			")",
		"CREATE TABLE IF NOT EXISTS hot_records (" +
			"path TEXT PRIMARY KEY, " +
			"score REAL NOT NULL, " +
			"updated_at_unix INTEGER NOT NULL, " +
			"last_seen_unix INTEGER NOT NULL, " +
			"last_read_unix INTEGER NOT NULL, " +
			"last_symbol_unix INTEGER NOT NULL, " +
			"last_search_unix INTEGER NOT NULL" +
			")",
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("ensure state tables: %w", err)
		}
	}
	return nil
}
