# Spec: Guard Against Duplicate Agent Reads

## 1. Goal
Prevent repeated re-reading of the same content by the agent within a short window.

If the agent runs the same read command and gets the same content again within 60 seconds, return:

`you have seen this content already. use --reread if you forgot.`

## 2. User-Facing Behavior

### 2.1 Duplicate detection rule
A response is considered duplicate when all are true:
1. Same normalized command key.
2. Same output content hash.
3. Previous identical result was seen less than or equal to configured timeout.
4. Command is not executed with `--reread`.

### 2.2 Output on duplicate
Instead of original content, print exactly:

`you have seen this content already. use --reread if you forgot.`

Exit code stays `0`.

### 2.3 `--reread` flag
Add global opt-out flag:
- `--reread` disables duplicate guard for current invocation.
- Flag is removed from argv before existing command parsing logic.
- Works for path reads and range reads, e.g.:
  - `repodex 10-30 internal/app/app.go --reread`
  - `repodex internal/app/app.go p:1 --reread`
  - `repodex search "foo|bar" internal --reread`

## 3. Scope of Guard (Phase 1)
Apply guard to read-heavy commands:
1. Implicit range read: `repodex <line_or_range> <path> [--json]`
2. Path-first read: `repodex <path> [info|p:<k>|N|-N]`
3. `search` / `q`
4. `grep`
5. `symbol`
6. `files`
7. `map` / `map snapshot` / `map snapshot sync`
8. `rules`
9. `list`

Do not apply in phase 1:
1. `sync`, `update`, `status`, `init`, `version`, `hash`, `etag`, `tokens` (can be added later).

JSON mode:
1. If command has explicit JSON output mode, skip guard (to keep machine-readable output stable).
2. For current codebase this mainly applies to implicit range read `--json`.

## 3.1 Configurable timeout
Add runtime config key:

`read_guard_timeout_seconds`

Recommended naming:
1. `read_guard_timeout_seconds` (preferred; short and aligned with feature name).
2. `reread_protection_timeout_seconds` (valid but too verbose).

Behavior:
1. Default: `120`.
2. Min: `1`.
3. Max: `3600`.
4. Invalid values fallback to default `120`.

Window check uses this value instead of hardcoded 60 seconds.

## 4. Normalized Command Key
Command key must represent semantic command identity, not raw argv noise.

Format:
`<action>|<normalized-args>`

Rules:
1. Remove `--reread`.
2. Keep argument order as-is (order changes semantics for some commands).
3. Normalize path separators to `/` for path-like args.
4. Trim redundant surrounding spaces.
5. Include mode-relevant args (`p:`, ranges, `ext:`, `--case`, `--exact`, etc.).

Examples:
1. `repodex 10-20 internal\app\app.go` -> key uses `internal/app/app.go`
2. `repodex search "foo" internal app` and `repodex search "foo" app internal` are different keys (order preserved).

## 5. Content Hash
Hash exact bytes that would be printed to stdout for guarded commands (after command execution).

Hash algorithm:
1. Use existing `internal/hash` package (64-bit hex) for consistency and low overhead.
2. Store hash as lowercase hex string.

Important:
1. Hash includes headers and body exactly as produced.
2. If output changes by one byte, hash changes and guard does not trigger.

## 6. Cache Design

### 6.1 Storage path
Use project-local path:

`.repodex/read_guard_cache.json`

### 6.2 Entry schema
```json
{
  "version": 1,
  "entries": [
    {
      "command_key": "search|foo|internal/app",
      "content_hash": "2a4f...",
      "last_seen_unix": 1739300000
    }
  ]
}
```

### 6.3 Retention / pruning
On each write:
1. Drop entries older than `2 * read_guard_timeout_seconds`.
2. Keep max 10_000 entries (evict oldest by `last_seen_unix`).

## 7. Execution Flow
For guarded commands:
1. Capture stdout into buffer (instead of streaming directly).
2. Compute `command_key`.
3. Compute `content_hash` of captured bytes.
4. Load cache.
5. If duplicate match found within configured timeout and no `--reread`:
   - print duplicate warning line only;
   - do not print captured content;
   - do not update `last_seen_unix` (keeps strict window behavior).
6. Otherwise:
   - print captured content as-is;
   - upsert cache entry with current timestamp.
7. Save cache atomically (tmp + rename).

For unguarded commands:
1. Existing behavior unchanged.

## 8. Integration Plan

### 8.1 New module
Add `internal/app/read_guard.go`:
1. `type readGuardCache ...`
2. `func loadReadGuardCache(root string) (...)`
3. `func saveReadGuardCache(root string, cache ...) error`
4. `func normalizeCommandKey(args []string) string`
5. `func shouldGuard(args []string, parsedCmd ...) bool`
6. `func hasRereadFlag(args []string) bool`
7. `func stripRereadFlag(args []string) []string`
8. `func isDuplicateRead(...) bool`

### 8.2 App wiring
In `internal/app/app.go` `Run(args []string)`:
1. Detect and strip `--reread` before current parse flows.
2. Route command as today, but guarded commands execute via stdout capture wrapper.
3. Wrapper applies duplicate-check logic from section 7, using `cfg.ReadGuardTimeoutSeconds`.

### 8.3 Safety
1. If cache read fails: continue without blocking command (best effort) and log to stderr only if needed.
2. If cache write fails: still return successful command output.
3. If capture wrapper fails unexpectedly: fallback to direct execution.

## 9. Performance Constraints
1. Single read/write of a small JSON cache per guarded invocation.
2. Keep memory bounded:
   - if captured output exceeds 8 MB, skip guard and stream directly (avoid high memory spikes).
3. Hashing is linear in output bytes and acceptable for current command sizes.

## 10. Concurrency
Multiple repodex processes may run simultaneously.

Approach:
1. Write cache via temp file + atomic rename.
2. On save conflict, retry once with fresh load/merge.
3. Treat cache as opportunistic; never fail user command on lock/race.

## 11. Tests

### 11.1 Unit tests
1. `--reread` stripping and detection.
2. Command key normalization.
3. Duplicate match window logic (<=timeout true, >timeout false).
4. Cache pruning and max-entry eviction.

### 11.2 Integration tests
1. Same guarded command twice within configured timeout -> second returns warning line.
2. Same command + changed output -> no warning.
3. Same command within configured timeout + `--reread` -> full output returned.
4. JSON mode command -> no guard behavior.
5. Different command same output hash -> no warning (key differs).

## 12. Rollout
1. Implement behind default-enabled behavior (no extra config required).
2. Add config keys in `.repodex.json`:
   - `read_guard_enabled: true` (default true).
   - `read_guard_timeout_seconds: 120` (default 120).

---

# Decision Addendum: Full SQLite Index Storage (Go/No-Go)

## A. Current state
1. SQLite currently stores only metadata/cache layers (`meta`, `cachex`).
2. Main search index remains file-based (`files.dat`, `chunks.dat`, `terms.dat`, `postings.dat`).

## B. Decision rule
Move full index to SQLite only if at least one reliability trigger is true and performance is not worse than thresholds below.

### B.1 Reliability triggers (any one is enough)
1. Reproducible corruption/race incidents in file index format under normal usage.
2. Need for atomic multi-part index updates (single transaction semantics).
3. Need for robust multi-writer behavior without custom lock orchestration.

### B.2 Performance thresholds (must all pass)
1. Query p95 latency: no worse than +10% versus current file backend on representative workloads.
2. Sync/index update throughput: at least 90% of current baseline.
3. CPU overhead during steady query load: no worse than +15%.
4. Disk growth: no worse than +20% after compaction policy.

If thresholds fail, do not migrate full index yet.

## C. Evaluation plan (minimal)
1. Build side-by-side benchmark harness:
   - backend `file` vs backend `sqlite`.
2. Run three workloads:
   - cold start + first query,
   - warm repeated queries,
   - index sync with incremental file changes.
3. Record:
   - p50/p95 query latency,
   - ops/s,
   - sync duration,
   - CPU%,
   - DB/index size on disk.
4. Repeat each workload at least 5 times; compare medians and p95.

## D. Recommended phased rollout (if Go)
1. Phase 1: dual-write optional (`sqlite` + existing files), read from existing files.
2. Phase 2: read switch flag (`index_backend=sqlite`) for opt-in users.
3. Phase 3: default `sqlite` if metrics remain within thresholds.
4. Phase 4: deprecate file backend after stability window.

## E. Config shape (future)
1. `index_backend`: `file` | `sqlite` (default `file` until Go decision).
2. `sqlite_index_busy_timeout_ms`: integer (optional tuning).
3. `sqlite_index_wal`: bool (default true).
