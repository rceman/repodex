# task_dex_006 - Handle repodex SQLite lock contention on normal search usage

`repodex search` is still failing on normal usage with SQLite lock errors.

Observed failure:
- `database is locked (261)`
- reproduced during: `repodex search "SQLite-backed global task storage" tasks internal docs`

Required outcome:
- make normal `repodex` usage resilient to expected local lock contention
- fix the locking/concurrency path instead of relying on operator retries
- keep output compact and explicit
- add tests or reproducible validation for the lock-handling behavior

Goal:
- normal single-user/agent workflows should not fail with raw SQLite lock errors during routine search/read usage

1. Define implementation steps.
2. Define acceptance criteria.
