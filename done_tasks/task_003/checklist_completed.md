1. [x] Review `todo_tasks/task_003/task_003_search_integration.md` and finalize tie-break precedence relative to existing `entryRank` / match buckets.
2. [x] Load popularity + hot scores once in `runSearch` and compute candidate-path combined scores lazily.
3. [x] Thread score map into `renderQPage` / `orderStream` without changing matching logic or grep/idx quotas.
4. [x] Apply combined score only as a secondary sort key inside existing rank+match buckets.
5. [x] Add regression tests proving score-based movement only within same bucket.
6. [x] Add regression tests showing zero/expired scores preserve current ordering.
7. [x] Smoke-test `repodex q` ordering after hot/pop activity.
8. [x] Run `make test`.
9. [x] Run `make install`.
