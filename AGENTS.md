## Repodex-first navigation (mandatory)

This repo uses repodex as the primary navigation tool for agents.
Read `repodex.md` for mandatory steps, output formats, and command details (including the `repodex q` file headers which now include `:<lines>`).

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
