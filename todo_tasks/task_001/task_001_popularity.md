1. [ ] Add CLI support for `repodex popularity`, `repodex popularity sync`, and alias `repodex pop` / `repodex pop sync`.
2. [ ] Register `popularity` and `pop` in explicit-command parsing so path-first reads do not misparse them.
3. [ ] Implement SQLite-backed popularity storage (`pop_git_score` per path + sync metadata with `last_processed_commit`).
4. [ ] Implement `repodex popularity sync` bootstrap: full git history scan when no stored metadata exists.
5. [ ] Implement `HEAD` equality fast path (no-op when `last_processed_commit == HEAD`).
6. [ ] Implement ancestor check for incremental updates (`stored..HEAD`) and non-ancestor full rebuild fallback.
7. [ ] Implement git-history scoring v1 (touch-count based, deterministic, normalized/capped).
8. [ ] Implement `repodex popularity` output (top files + metadata header + paging).
9. [ ] Add tests for bootstrap/no-op/incremental/rebuild and parser alias behavior.
10. [ ] Run `make test` and `make install`.
