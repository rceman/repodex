## Repodex-first navigation (mandatory)

This repo uses repodex as the primary navigation tool for agents. Read: `repodex.md`

## Task workflow (mandatory)

When a task is provided via `task.md`, follow this process:

1) Read `task.md` fully before making any changes.

2) Reset the task checklist BEFORE implementation:
    - If `checklist.md` exists, delete it or overwrite it from scratch (do not append).
    - Create a fresh `checklist.md` for the current task:
        - Convert Acceptance criteria + Validation steps + any required output-format expectations into an actionable checklist.
        - Use Markdown checkboxes.

3) Implement the task.

4) Validate exactly as required in `task.md` (run the listed commands).

5) Update `checklist.md` AFTER implementation:
    - Check off every item.
    - Add evidence where applicable (commands run + key output snippets).

6) Do not conclude the task until:
    - `checklist.md` is fully checked, and
    - all validations are green.

Notes:
- Keep diffs minimal. No unrelated refactors.

