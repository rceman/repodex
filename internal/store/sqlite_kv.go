package store

import (
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	// Register the pure-Go SQLite driver used by SQL open calls in this package.
	_ "modernc.org/sqlite"
)

const (
	sqliteBusyTimeoutMS = 5000
	sqliteMaxRetries    = 20
	sqliteIdleTTL       = 45 * time.Second
)

type sqliteHandle struct {
	db       *sql.DB
	putStmt  *sql.Stmt
	getStmt  *sql.Stmt
	mu       sync.Mutex
	refs     int
	lastUsed time.Time
	closed   bool
}

type sqlitePool struct {
	mu      sync.Mutex
	handles map[string]*sqliteHandle
	once    sync.Once
}

var (
	globalSQLitePool = &sqlitePool{handles: make(map[string]*sqliteHandle)}
	sqlitePathLocks  sync.Map
)

// SQLitePut upserts a value into the bucket/key tuple in the SQLite KV store.
func SQLitePut(dbPath string, bucket string, key string, value []byte) error {
	if shouldDisablePooling(dbPath) {
		return sqlitePutOneShot(dbPath, bucket, key, value)
	}
	h, release, err := globalSQLitePool.acquire(dbPath)
	if err != nil {
		return err
	}
	defer release()
	return withRetry(func() error {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.closed {
			return errors.New("sqlite handle closed")
		}
		_, execErr := h.putStmt.Exec(bucket, key, value, time.Now().Unix())
		return execErr
	})
}

// SQLiteGet fetches a value by bucket/key from the SQLite KV store.
func SQLiteGet(dbPath string, bucket string, key string) ([]byte, bool, error) {
	if shouldDisablePooling(dbPath) {
		return sqliteGetOneShot(dbPath, bucket, key)
	}
	h, release, err := globalSQLitePool.acquire(dbPath)
	if err != nil {
		return nil, false, err
	}
	defer release()
	var payload []byte
	err = withRetry(func() error {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.closed {
			return errors.New("sqlite handle closed")
		}
		rowErr := h.getStmt.QueryRow(bucket, key).Scan(&payload)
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

func sqlitePutOneShot(dbPath string, bucket string, key string, value []byte) error {
	lock := sqliteLockForPath(dbPath)
	lock.Lock()
	defer lock.Unlock()
	db, putStmt, getStmt, err := openSQLite(dbPath)
	if err != nil {
		return err
	}
	defer func() {
		_ = putStmt.Close()
		_ = getStmt.Close()
		_ = db.Close()
	}()
	return withRetry(func() error {
		_, execErr := putStmt.Exec(bucket, key, value, time.Now().Unix())
		return execErr
	})
}

func sqliteGetOneShot(dbPath string, bucket string, key string) ([]byte, bool, error) {
	lock := sqliteLockForPath(dbPath)
	lock.Lock()
	defer lock.Unlock()
	db, putStmt, getStmt, err := openSQLite(dbPath)
	if err != nil {
		return nil, false, err
	}
	defer func() {
		_ = putStmt.Close()
		_ = getStmt.Close()
		_ = db.Close()
	}()
	var payload []byte
	err = withRetry(func() error {
		rowErr := getStmt.QueryRow(bucket, key).Scan(&payload)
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

func withRetry(fn func() error) error {
	for attempt := 0; attempt < sqliteMaxRetries; attempt++ {
		runErr := fn()
		if runErr == nil {
			return nil
		}
		if isSQLiteRetriable(runErr) {
			time.Sleep(time.Duration(attempt+1) * 4 * time.Millisecond)
			continue
		}
		return runErr
	}
	return errors.New("sqlite busy timeout exceeded")
}

func isSQLiteRetriable(err error) bool {
	return isSQLiteBusy(err) || isSQLiteTransientEOF(err)
}

func isSQLiteTransientEOF(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	msg := strings.ToUpper(err.Error())
	return strings.Contains(msg, "UNEXPECTED EOF")
}

func openSQLite(dbPath string) (*sql.DB, *sql.Stmt, *sql.Stmt, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, nil, nil, err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, nil, nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(8)
	db.SetConnMaxLifetime(0)
	if err := withRetry(func() error {
		if _, err := db.Exec("PRAGMA busy_timeout=" + strconv.Itoa(sqliteBusyTimeoutMS)); err != nil {
			return err
		}
		if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
			return err
		}
		if _, err := db.Exec("PRAGMA synchronous=NORMAL"); err != nil {
			return err
		}
		return ensureKVSchema(db)
	}); err != nil {
		_ = db.Close()
		return nil, nil, nil, err
	}
	putStmt, err := db.Prepare(
		"INSERT INTO kv_store(bucket, k, v, updated_at_unix) VALUES(?, ?, ?, ?) " +
			"ON CONFLICT(bucket, k) DO UPDATE SET v=excluded.v, updated_at_unix=excluded.updated_at_unix",
	)
	if err != nil {
		_ = db.Close()
		return nil, nil, nil, err
	}
	getStmt, err := db.Prepare("SELECT v FROM kv_store WHERE bucket=? AND k=? LIMIT 1")
	if err != nil {
		_ = putStmt.Close()
		_ = db.Close()
		return nil, nil, nil, err
	}
	return db, putStmt, getStmt, nil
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

func (p *sqlitePool) acquire(dbPath string) (*sqliteHandle, func(), error) {
	p.once.Do(func() { go p.reaper() })
	p.mu.Lock()
	h, ok := p.handles[dbPath]
	if !ok {
		db, putStmt, getStmt, err := openSQLite(dbPath)
		if err != nil {
			p.mu.Unlock()
			return nil, nil, err
		}
		h = &sqliteHandle{db: db, putStmt: putStmt, getStmt: getStmt, lastUsed: time.Now()}
		p.handles[dbPath] = h
	}
	h.refs++
	p.mu.Unlock()
	return h, func() { p.release(h) }, nil
}

func (p *sqlitePool) release(h *sqliteHandle) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if h.refs > 0 {
		h.refs--
	}
	h.lastUsed = time.Now()
}

func (p *sqlitePool) reaper() {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		p.mu.Lock()
		for path, h := range p.handles {
			if h.refs > 0 || now.Sub(h.lastUsed) < sqliteIdleTTL {
				continue
			}
			if err := h.close(); err == nil {
				delete(p.handles, path)
			}
		}
		p.mu.Unlock()
	}
}

func (h *sqliteHandle) close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil
	}
	if h.putStmt != nil {
		_ = h.putStmt.Close()
	}
	if h.getStmt != nil {
		_ = h.getStmt.Close()
	}
	if h.db != nil {
		_ = h.db.Close()
	}
	h.closed = true
	return nil
}

// CloseAllSQLiteHandlesForTest force closes pooled SQLite handles for tests.
func CloseAllSQLiteHandlesForTest() {
	globalSQLitePool.mu.Lock()
	defer globalSQLitePool.mu.Unlock()
	for path, h := range globalSQLitePool.handles {
		_ = h.close()
		delete(globalSQLitePool.handles, path)
	}
}

func sqliteLockForPath(dbPath string) *sync.Mutex {
	key := strings.ToLower(filepath.Clean(dbPath))
	if raw, ok := sqlitePathLocks.Load(key); ok {
		return raw.(*sync.Mutex)
	}
	mu := &sync.Mutex{}
	actual, _ := sqlitePathLocks.LoadOrStore(key, mu)
	return actual.(*sync.Mutex)
}

func shouldDisablePooling(dbPath string) bool {
	if os.Getenv("REPODEX_SQLITE_POOL_FORCE") == "1" {
		return false
	}
	if os.Getenv("REPODEX_SQLITE_POOL_DISABLE") == "1" {
		return true
	}
	path := strings.ToLower(filepath.Clean(dbPath))
	temp := strings.ToLower(filepath.Clean(os.TempDir()))
	if strings.HasPrefix(path, temp+string(os.PathSeparator)) {
		return true
	}
	return strings.Contains(path, string(os.PathSeparator)+"appdata"+string(os.PathSeparator)+"local"+string(os.PathSeparator)+"temp"+string(os.PathSeparator))
}
