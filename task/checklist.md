1. [ ] Review `todo_tasks/task_001/task_001_popularity.md` and finalize v1 output format/details before coding.
2. [ ] Add CLI support for `repodex popularity`, `repodex popularity sync`, and alias `repodex pop`.
3. [ ] Register `popularity` and `pop` in explicit-command parsing (prevent path-read misparse).
4. [ ] Implement SQLite popularity storage + sync metadata (`last_processed_commit`).
5. [ ] Implement `repodex popularity sync` bootstrap/full rebuild and no-op-on-same-HEAD fast path.
6. [ ] Implement ancestor-check incremental sync and non-ancestor rebuild fallback.
7. [ ] Implement git-history scoring v1 and normalized/capped popularity scores.
8. [ ] Implement `repodex popularity` output command (header + top files + paging).
9. [ ] Add tests for parser alias, bootstrap/no-op/incremental/rebuild, and popularity output.
10. [ ] Run `make test`.
11. [ ] Run `make install`.
