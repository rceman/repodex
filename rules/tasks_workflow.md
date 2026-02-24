# Tasks Workflow (Canonical)

This repo uses a 3-folder task workflow so there is always exactly one active task.

## Folders

- `todo_tasks/`
  - Backlog / future tasks (canonical task definitions before work starts).
  - Task docs live under `todo_tasks/task_<num>/...`.
  - `todo_tasks/tasks.txt` is the queue/index.

- `task/`
  - The single active task workspace (exactly one current task).
  - Contains execution state/checklists for the task currently being worked.
  - This is a working area, not the canonical backlog definition.

- `done_tasks/`
  - Completed task archive.
  - Completed task docs live under `done_tasks/task_<num>/...`.
  - `done_tasks/tasks.txt` is the completion log.

## Required files in `task/`

- `task/checklist.md`
  - Current execution checklist with progress (`1. [ ] ...`, `1. [x] ...`).
- `task/README.md` (or a small pointer file)
  - Must state the source task path, e.g. `source_task=todo_tasks/task_001`.
- Optional: `task/notes.md`
  - Implementation notes, blockers, decisions, temporary context.

## Task lifecycle

1. Pick the next task from `todo_tasks/tasks.txt`.
2. Create/refresh `task/` for that task.
3. Add `task/README.md` pointing to the source task in `todo_tasks/`.
4. Create/update `task/checklist.md` as the execution checklist for the active work.
5. Implement until all checklist items are complete.
6. When complete:
   - mark all items complete in `task/checklist.md`
   - move the task definition folder from `todo_tasks/task_<num>/` to `done_tasks/task_<num>/`
   - copy or move the final `task/checklist.md` into `done_tasks/task_<num>/` (recommended: keep completion checklist snapshot)
   - move the task line from `todo_tasks/tasks.txt` to `done_tasks/tasks.txt`
   - reset `task/` for the next task

## Rules

- There must be only one active task in `task/` at a time.
- Do not treat `task/` as backlog storage.
- Do not leave completed tasks in `todo_tasks/`.
- Keep task numbering stable (`task_001`, `task_002`, ...).
- Use numbered checklist format for all task docs and checklists.

## Notes for existing older folders

If older folders such as `tasks/`, `current_tasks/`, or `future_tasks/` exist, treat them as legacy and migrate active usage to:
- `todo_tasks/`
- `task/`
- `done_tasks/`
