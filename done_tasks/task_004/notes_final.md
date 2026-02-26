# Active Task Notes (`task_004`)

- Source task docs:
  - `todo_tasks/task_004/task_004_hot_pop_quality.md`
  - `todo_tasks/task_004/task_004_subtasks.md`
- Start with low-risk maintenance hooks in `runSearch` (lazy prune) before changing scoring behavior.
- Keep repodex agent-first: token efficiency and minimal CLI surface take priority over new flags.
- Implemented in current slice:
  - `q/search` lazily prunes popularity (missing files) and hot (expired/low-value) stores
  - `q/search` adds a low-weight `search` hot bump for the first displayed file on page 1 (cooldowned)
- Remaining focus:
  - tune hot cooldown/weights further if needed
  - improve git popularity scoring quality (recency weighting / churn dampening)
