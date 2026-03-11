package store

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestSQLiteKVConcurrentAccess(t *testing.T) {
	CloseAllSQLiteHandlesForTest()
	t.Cleanup(CloseAllSQLiteHandlesForTest)
	dbPath := filepath.Join(t.TempDir(), ".repodex", "state.db")
	bucket := "bench"
	const workers = 8
	const loops = 60
	var wg sync.WaitGroup
	errCh := make(chan error, workers*2)

	for i := 0; i < workers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				key := fmt.Sprintf("w:%d:k:%d", i, j%64)
				val := []byte(fmt.Sprintf("v:%d:%d", i, j))
				if err := SQLitePut(dbPath, bucket, key, val); err != nil {
					errCh <- err
					return
				}
			}
		}()
	}
	for i := 0; i < workers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				key := fmt.Sprintf("w:%d:k:%d", i, j%64)
				_, _, err := SQLiteGet(dbPath, bucket, key)
				if err != nil {
					errCh <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent sqlite kv access failed: %v", err)
	}
}

func TestOpenSQLiteBusyTimeoutBeforeJournalMode(t *testing.T) {
	CloseAllSQLiteHandlesForTest()
	t.Cleanup(CloseAllSQLiteHandlesForTest)

	dbPath := filepath.Join(t.TempDir(), ".repodex", "state.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatalf("create sqlite dir: %v", err)
	}
	locker, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open locker db: %v", err)
	}
	defer func() {
		if closeErr := locker.Close(); closeErr != nil {
			t.Fatalf("close locker db: %v", closeErr)
		}
	}()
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
	db, putStmt, getStmt, err := openSQLite(dbPath)
	<-release
	if err != nil {
		t.Fatalf("openSQLite returned busy error before timeout could apply: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Fatalf("close db: %v", closeErr)
		}
	}()
	defer func() {
		if closeErr := putStmt.Close(); closeErr != nil {
			t.Fatalf("close put stmt: %v", closeErr)
		}
	}()
	defer func() {
		if closeErr := getStmt.Close(); closeErr != nil {
			t.Fatalf("close get stmt: %v", closeErr)
		}
	}()
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("openSQLite returned too early, busy_timeout likely did not apply: %v", elapsed)
	}
}

func TestIsSQLiteRetriable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "busy", err: errors.New("SQLITE_BUSY: database is locked"), want: true},
		{name: "eof", err: io.EOF, want: true},
		{name: "unexpected eof", err: io.ErrUnexpectedEOF, want: true},
		{name: "wrapped unexpected eof", err: fmt.Errorf("query failed: %w", io.ErrUnexpectedEOF), want: true},
		{name: "message unexpected eof", err: errors.New("unexpected EOF"), want: true},
		{name: "other", err: errors.New("disk I/O error"), want: false},
	}
	for _, tc := range cases {
		if got := isSQLiteRetriable(tc.err); got != tc.want {
			t.Fatalf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

func BenchmarkSQLiteKVPutParallel(b *testing.B) {
	CloseAllSQLiteHandlesForTest()
	b.Setenv("REPODEX_SQLITE_POOL_FORCE", "1")
	dbPath := filepath.Join(b.TempDir(), ".repodex", "state.db")
	b.Cleanup(CloseAllSQLiteHandlesForTest)
	bucket := "bench_put"
	var count atomic.Int64
	var failed atomic.Value
	latencies := make([]int64, 0, minInt(b.N, 20000))
	var latMu sync.Mutex
	startWall := time.Now()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		localN := 0
		for pb.Next() {
			if failed.Load() != nil {
				continue
			}
			n := count.Add(1)
			key := fmt.Sprintf("k:%d", n%2048)
			payload := []byte(fmt.Sprintf("payload-%d", n))
			t0 := time.Now()
			if err := SQLitePut(dbPath, bucket, key, payload); err != nil {
				failed.Store(err)
				return
			}
			localN++
			if localN%8 == 0 {
				ns := time.Since(t0).Nanoseconds()
				latMu.Lock()
				if len(latencies) < cap(latencies) {
					latencies = append(latencies, ns)
				}
				latMu.Unlock()
			}
		}
	})
	b.StopTimer()
	if err, _ := failed.Load().(error); err != nil {
		b.Fatalf("SQLitePut failed: %v", err)
	}

	elapsed := time.Since(startWall).Seconds()
	if elapsed > 0 {
		b.ReportMetric(float64(b.N)/elapsed, "ops/s")
	}
	reportLatencyMetrics(b, latencies)
}

func BenchmarkSQLiteKVGetParallel(b *testing.B) {
	CloseAllSQLiteHandlesForTest()
	b.Setenv("REPODEX_SQLITE_POOL_FORCE", "1")
	dbPath := filepath.Join(b.TempDir(), ".repodex", "state.db")
	b.Cleanup(CloseAllSQLiteHandlesForTest)
	bucket := "bench_get"
	const seed = 4096
	for i := 0; i < seed; i++ {
		key := fmt.Sprintf("k:%d", i)
		if err := SQLitePut(dbPath, bucket, key, []byte("value")); err != nil {
			b.Fatalf("seed put failed: %v", err)
		}
	}

	var count atomic.Int64
	var failed atomic.Value
	latencies := make([]int64, 0, minInt(b.N, 20000))
	var latMu sync.Mutex
	startWall := time.Now()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		localN := 0
		for pb.Next() {
			if failed.Load() != nil {
				continue
			}
			n := int(count.Add(1))
			key := fmt.Sprintf("k:%d", n%seed)
			t0 := time.Now()
			_, ok, err := SQLiteGet(dbPath, bucket, key)
			if err != nil {
				failed.Store(err)
				return
			}
			if !ok {
				failed.Store(fmt.Errorf("missing key %s", key))
				return
			}
			localN++
			if localN%8 == 0 {
				ns := time.Since(t0).Nanoseconds()
				latMu.Lock()
				if len(latencies) < cap(latencies) {
					latencies = append(latencies, ns)
				}
				latMu.Unlock()
			}
		}
	})
	b.StopTimer()
	if err, _ := failed.Load().(error); err != nil {
		b.Fatalf("SQLiteGet failed: %v", err)
	}

	elapsed := time.Since(startWall).Seconds()
	if elapsed > 0 {
		b.ReportMetric(float64(b.N)/elapsed, "ops/s")
	}
	reportLatencyMetrics(b, latencies)
}

func reportLatencyMetrics(b *testing.B, latencies []int64) {
	if len(latencies) == 0 {
		return
	}
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p50 := latencies[len(latencies)/2]
	p95Idx := int(float64(len(latencies)-1) * 0.95)
	if p95Idx < 0 {
		p95Idx = 0
	}
	p95 := latencies[p95Idx]
	b.ReportMetric(float64(p50)/1_000_000.0, "p50_ms")
	b.ReportMetric(float64(p95)/1_000_000.0, "p95_ms")
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}
