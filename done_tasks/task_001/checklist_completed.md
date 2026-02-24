1. [x] Review `todo_tasks/task_001/task_001_popularity.md` and finalize v1 output format/details before coding.
2. [x] Add CLI support for `repodex popularity`, `repodex popularity sync`, and alias `repodex pop`.
3. [x] Register `popularity` and `pop` in explicit-command parsing (prevent path-read misparse).
4. [x] Implement SQLite popularity storage + sync metadata (`last_processed_commit`).
5. [x] Implement `repodex popularity sync` bootstrap/full rebuild and no-op-on-same-HEAD fast path.
6. [x] Implement ancestor-check incremental sync and non-ancestor rebuild fallback.
7. [x] Implement git-history scoring v1 and normalized/capped popularity scores.
8. [x] Implement `repodex popularity` output command (header + top files + paging).
9. [x] Add tests for parser alias, bootstrap/no-op/incremental/rebuild, and popularity output.
10. [x] Run `make test`.
11. [x] Run `make install`.
