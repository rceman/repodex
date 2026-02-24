1. [ ] Implement local `hot_local_score` storage in SQLite (separate from git popularity data).
2. [ ] Implement lazy decay math and caps (`hot_half_life`, `max_score_hot`, threshold).
3. [ ] Implement per-file/event-class cooldown dedup (`30s`) to avoid read spam.
4. [ ] Add bump hooks for successful file reads and symbol reads only (v1 trigger matrix).
5. [ ] Implement `repodex hot` command output with combined columns: `rank`, `hot`, `pop`, `last_seen`.
6. [ ] Add `--by=hot|pop|rank|recent` sorting and paging for `repodex hot`.
7. [ ] Add tests for decay, cooldown, persistence, ordering, and combined rendering with stubbed popularity.
8. [ ] Run `make test` and `make install`.
