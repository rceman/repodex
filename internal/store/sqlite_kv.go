package store

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const (
	sqliteBusyTimeoutMS = 5000
	sqliteMaxRetries    = 20
)

var sqlitePathLocks sync.Map

func SQLitePut(dbPath string, bucket string, key string, value []byte) error {
	lock := sqliteLockForPath(dbPath)
	lock.Lock()
	defer lock.Unlock()
	return withSQLite(dbPath, func(db *sql.DB) error {
		_, err := db.Exec(
			"INSERT INTO kv_store(bucket, k, v, updated_at_unix) VALUES(?, ?, ?, ?) "+
				"ON CONFLICT(bucket, k) DO UPDATE SET v=excluded.v, updated_at_unix=excluded.updated_at_unix",
			bucket,
			key,
			value,
			time.Now().Unix(),
		)
		return err
	})
}

func SQLiteGet(dbPath string, bucket string, key string) ([]byte, bool, error) {
	lock := sqliteLockForPath(dbPath)
	lock.Lock()
	defer lock.Unlock()
	var payload []byte
	err := withSQLite(dbPath, func(db *sql.DB) error {
		rowErr := db.QueryRow("SELECT v FROM kv_store WHERE bucket=? AND k=? LIMIT 1", bucket, key).Scan(&payload)
		if errors.Is(rowErr, sql.ErrNoRows) {
			return nil
		}
		return rowErr
	})
	if err != nil {
		return nil, false, err
	}
	if payload == nil {
		return nil, false, nil
	}
	return payload, true, nil
}

func withSQLite(dbPath string, fn func(*sql.DB) error) error {
	db, err := openSQLite(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	for attempt := 0; attempt < sqliteMaxRetries; attempt++ {
		runErr := fn(db)
		if runErr == nil {
			return nil
		}
		if isSQLiteBusy(runErr) {
			time.Sleep(time.Duration(attempt+1) * 4 * time.Millisecond)
			continue
		}
		return runErr
	}
	return errors.New("sqlite busy timeout exceeded")
}

func openSQLite(dbPath string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA synchronous=NORMAL"); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA busy_timeout=" + strconv.Itoa(sqliteBusyTimeoutMS)); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := ensureKVSchema(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func ensureKVSchema(db *sql.DB) error {
	_, err := db.Exec(
		"CREATE TABLE IF NOT EXISTS kv_store (" +
			"bucket TEXT NOT NULL, " +
			"k TEXT NOT NULL, " +
			"v BLOB NOT NULL, " +
			"updated_at_unix INTEGER NOT NULL, " +
			"PRIMARY KEY(bucket, k)" +
			")",
	)
	return err
}

func isSQLiteBusy(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToUpper(err.Error())
	return strings.Contains(msg, "SQLITE_BUSY") || strings.Contains(msg, "DATABASE IS LOCKED")
}

func sqliteLockForPath(dbPath string) *sync.Mutex {
	if raw, ok := sqlitePathLocks.Load(dbPath); ok {
		return raw.(*sync.Mutex)
	}
	mu := &sync.Mutex{}
	actual, _ := sqlitePathLocks.LoadOrStore(dbPath, mu)
	return actual.(*sync.Mutex)
}
