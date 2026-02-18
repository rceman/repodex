1. [ ] Define scope and invariants
2. [ ] List all JSON-backed persistence paths (`meta`, cache entries, token/map caches, read-guard cache) and mark read/write frequency and data size.
3. [ ] Choose SQLite layout: one DB in `.repodex`, WAL mode, `busy_timeout`, and minimal fsync settings balancing durability vs latency.
4. [ ] Design schema v1 with strict primary keys for hot lookups (path hash, rel path, key+range), plus migration/version table.
5. [ ] Implement a thin storage interface so current callers (`store`, `cachex`, token/map/read guard caches) can switch backend without touching command logic.
6. [ ] Implement SQLite backend for `meta` and `cachex` first (highest impact on EOF/race issues), keeping JSON fallback behind a feature flag.
7. [ ] Add transactional write paths with prepared statements and batched commits for index sync to minimize write amplification.
8. [ ] Add read-through + write-through compatibility mode: read SQLite first, fallback to JSON once, then upsert into SQLite.
9. [ ] Build one-time migration command (or auto-migrate on startup) to import existing JSON cache/meta into SQLite safely and idempotently.
10. [ ] Add robust concurrency tests: multi-process writers/readers, lock contention, crash-safe recovery, and no `unexpected EOF` regressions.
11. [ ] Add performance benchmarks (cold start, repeated search, index sync) and compare JSON vs SQLite latency/cpu/io.
12. [ ] Optimize indexes/query plans based on benchmark hotspots; keep DB size bounded with periodic prune/vacuum policy.
13. [ ] Roll out in phases: opt-in flag -> default-on -> remove JSON writes after stability window.
14. [ ] Update docs/rules and troubleshooting with new DB path, migration behavior, backup/reset procedure, and failure recovery steps.
