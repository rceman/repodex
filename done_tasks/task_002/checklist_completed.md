1. [x] Review `todo_tasks/task_002/task_002_hot.md` and `todo_tasks/task_002/task_002_subtasks.md`; finalize v1 `repodex hot` output format and sorting fields.
2. [x] Implement SQLite-backed local hot store (`hot_local_score`, `last_seen`, dedup timestamps), kept separate from popularity data.
3. [x] Implement lazy decay (`hot_half_life`), caps, and prune behavior for bounded storage.
4. [x] Implement per-file + event-class cooldown dedup (`30s`) to avoid repeated read spam.
5. [x] Hook hot bumps into successful file reads:
   `repodex <line|start-end> <path>` and path-first read modes.
6. [x] Hook hot bumps into successful `repodex symbol <path> <line>` reads.
7. [x] Implement `repodex hot` command output using popularity + hot combined ranking (`rank`, `hot`, `pop`, `last_seen`).
8. [x] Add `repodex hot` paging and sorting (`--by=hot|pop|rank|recent`) if included in v1.
9. [x] Add tests for decay, cooldown, persistence, ordering, and rendering with popularity baseline.
10. [x] Run `make test`.
11. [x] Run `make install`.
