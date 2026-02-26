## Repodex-first navigation (mandatory)

This repo uses repodex as the primary navigation tool for agents.
Read `repodex.md` for mandatory steps, output formats, and command details (including the `repodex q` file headers which now include `:<lines>`).

Repodex is agent-first (not human-first).
Top priority for repodex design is token efficiency.
Prefer simpler commands and defaults over adding flags/params, and minimize CLI surface area to reduce agent confusion and misuse.

## Project-local executables (mandatory)

All executables/binaries produced or unpacked by repodex must be written to and executed from the project-local `.repodex` folder to avoid permission issues.

## Perf plan requests (mandatory)

Always prioritize maximum performance and low resource usage when designing solutions.

When the user asks to "create perf plan", "create optimization plan", "plan optimization", or similar, do the following:
- If a target file is specified, create `<path>.perf.md` next to it (example: `internal/app/tokens.go.perf.md`).
- If no target file is specified, ask which file the plan is for (unless the file is obvious from recent context).
- Use a numbered checklist format: `1. [ ] ...` for each item.

When the user asks to "feature plan", "create feature plan", "plan feature", or similar, do the following:
- If a target file is specified, create `<path>.feat.md` next to it.
- If no target file is specified, ask which file the plan is for (unless the file is obvious from recent context).
- Use a numbered checklist format: `1. [ ] ...` for each item.

## New language support (mandatory)

When asked to add support for a new language, follow both specs:
- Profile + detection + indexing/tokenization: `spec_example/new_profile_spec.md`
- Map/structure support: `spec_example/new_map_structure_spec.md`

Do not skip any sections; treat both specs as the checklist of required steps.

## Task workflow (mandatory)

Use the repo task workflow documented in `rules/tasks_workflow.md` for planning/execution tracking:
- `todo_tasks/` = future/backlog tasks
- `task/` = exactly one active task (current work)
- `done_tasks/` = completed tasks

When a task is started, the active execution checklist must live in `task/checklist.md` and reference the source task in `todo_tasks/`.
