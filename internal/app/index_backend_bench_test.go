package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/memkit/repodex/internal/config"
	"github.com/memkit/repodex/internal/search"
	"github.com/memkit/repodex/internal/store"
)

func BenchmarkIndexBackendSync(b *testing.B) {
	for _, mode := range []struct {
		name      string
		forcePool bool
		disable   bool
	}{
		{name: "pooled", forcePool: true},
		{name: "one_shot", disable: true},
	} {
		b.Run(mode.name, func(b *testing.B) {
			store.CloseAllSQLiteHandlesForTest()
			b.Cleanup(store.CloseAllSQLiteHandlesForTest)
			if mode.forcePool {
				b.Setenv("REPODEX_SQLITE_POOL_FORCE", "1")
				b.Setenv("REPODEX_SQLITE_POOL_DISABLE", "0")
			}
			if mode.disable {
				b.Setenv("REPODEX_SQLITE_POOL_DISABLE", "1")
				b.Setenv("REPODEX_SQLITE_POOL_FORCE", "0")
			}
			durations := make([]int64, 0, b.N)
			baseDir := mustBenchBaseDir(b, "sync_"+mode.name)
			b.Cleanup(func() { _ = os.RemoveAll(baseDir) })
			for i := 0; i < b.N; i++ {
				root := filepath.Join(baseDir, fmt.Sprintf("iter_%03d", i))
				if err := os.RemoveAll(root); err != nil {
					b.Fatalf("cleanup root: %v", err)
				}
				if err := writeBenchRepo(root, 220, 24); err != nil {
					b.Fatalf("write bench repo: %v", err)
				}
				start := time.Now()
				if err := runIndexSync(root); err != nil {
					b.Fatalf("runIndexSync: %v", err)
				}
				store.CloseAllSQLiteHandlesForTest()
				durations = append(durations, time.Since(start).Nanoseconds())
			}
			reportLatencyMS(b, durations)
		})
	}
}

func BenchmarkIndexBackendQuery(b *testing.B) {
	for _, mode := range []struct {
		name      string
		forcePool bool
		disable   bool
	}{
		{name: "pooled", forcePool: true},
		{name: "one_shot", disable: true},
	} {
		b.Run(mode.name, func(b *testing.B) {
			store.CloseAllSQLiteHandlesForTest()
			if mode.forcePool {
				b.Setenv("REPODEX_SQLITE_POOL_FORCE", "1")
				b.Setenv("REPODEX_SQLITE_POOL_DISABLE", "0")
			}
			if mode.disable {
				b.Setenv("REPODEX_SQLITE_POOL_DISABLE", "1")
				b.Setenv("REPODEX_SQLITE_POOL_FORCE", "0")
			}
			baseDir := mustBenchBaseDir(b, "query_"+mode.name)
			b.Cleanup(func() { _ = os.RemoveAll(baseDir) })
			root := filepath.Join(baseDir, "run")
			if err := os.RemoveAll(root); err != nil {
				b.Fatalf("cleanup root: %v", err)
			}
			if err := writeBenchRepo(root, 280, 30); err != nil {
				b.Fatalf("write bench repo: %v", err)
			}
			if err := runIndexSync(root); err != nil {
				b.Fatalf("runIndexSync: %v", err)
			}
			cfg, profiles, rules, err := loadSearchState(root)
			if err != nil {
				b.Fatalf("loadSearchState: %v", err)
			}
			opts := search.Options{
				TopK:       20,
				MaxPerFile: 5,
				WordsOnly:  false,
				MatchCase:  false,
				Scope:      false,
			}
			_ = cfg
			_ = profiles
			var n atomic.Int64
			latencies := make([]int64, 0, minIntBench(b.N, 20000))
			var latMu sync.Mutex
			var failed atomic.Value
			startWall := time.Now()
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				local := 0
				for pb.Next() {
					if failed.Load() != nil {
						continue
					}
					idx := n.Add(1) % 17
					q := fmt.Sprintf("needle_%d", idx)
					t0 := time.Now()
					report, qErr := search.SearchMixed(root, q, opts)
					if qErr != nil {
						failed.Store(qErr)
						return
					}
					if len(report.Results) == 0 {
						failed.Store(fmt.Errorf("no results for %s", q))
						return
					}
					local++
					if local%8 == 0 {
						ns := time.Since(t0).Nanoseconds()
						latMu.Lock()
						if len(latencies) < cap(latencies) {
							latencies = append(latencies, ns)
						}
						latMu.Unlock()
					}
					_ = rules
				}
			})
			b.StopTimer()
			if errVal, _ := failed.Load().(error); errVal != nil {
				b.Fatalf("query benchmark failed: %v", errVal)
			}
			elapsed := time.Since(startWall).Seconds()
			if elapsed > 0 {
				b.ReportMetric(float64(b.N)/elapsed, "ops/s")
			}
			reportLatencyMS(b, latencies)
			store.CloseAllSQLiteHandlesForTest()
		})
	}
}

func reportLatencyMS(b *testing.B, values []int64) {
	if len(values) == 0 {
		return
	}
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	p50 := values[len(values)/2]
	p95Idx := int(float64(len(values)-1) * 0.95)
	if p95Idx < 0 {
		p95Idx = 0
	}
	p95 := values[p95Idx]
	b.ReportMetric(float64(p50)/1_000_000.0, "p50_ms")
	b.ReportMetric(float64(p95)/1_000_000.0, "p95_ms")
}

func writeBenchRepo(root string, files int, lines int) error {
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		return err
	}
	cfg := config.UserConfig{
		Profiles: []string{"typescript"},
	}
	if err := config.SaveUserConfig(store.ConfigPath(root), cfg); err != nil {
		return err
	}
	for i := 0; i < files; i++ {
		var b strings.Builder
		b.WriteString("export function fn")
		b.WriteString(fmt.Sprintf("%d", i))
		b.WriteString("(): string {\n")
		for j := 0; j < lines; j++ {
			b.WriteString(fmt.Sprintf("  const v%d = \"needle_%d token_%d\";\n", j, i%17, j))
		}
		b.WriteString("  return \"ok\";\n}\n")
		path := filepath.Join(root, "src", fmt.Sprintf("f_%04d.ts", i))
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	if err := initGitRepo(root); err != nil {
		return err
	}
	return nil
}

func minIntBench(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func mustBenchBaseDir(b *testing.B, name string) string {
	b.Helper()
	wd, err := os.Getwd()
	if err != nil {
		b.Fatalf("getwd: %v", err)
	}
	base := filepath.Join(wd, ".repodex", "bench_index_backends", name)
	if err := os.MkdirAll(base, 0o755); err != nil {
		b.Fatalf("mkdir bench base: %v", err)
	}
	return base
}

func initGitRepo(root string) error {
	cmds := [][]string{
		{"git", "init"},
		{"git", "config", "user.email", "bench@repodex.local"},
		{"git", "config", "user.name", "bench"},
		{"git", "add", "."},
		{"git", "commit", "-m", "bench seed"},
	}
	for _, c := range cmds {
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s failed: %w: %s", strings.Join(c, " "), err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}
