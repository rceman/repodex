## Repodex-first navigation (mandatory)

This repo uses repodex as the primary navigation tool for agents.
Read `repodex.md` for mandatory steps, output formats, and command details (including the `repodex q` file headers which now include `:<lines>`).

## Rules file reference (mandatory)

In this repository, any mention of `rules.md` refers to `internal/app/rules.md`.

## Project-local executables (mandatory)

All executables/binaries produced or unpacked by repodex must be written to and executed from the project-local `.repodex` folder to avoid permission issues.

## Formatting and validation (mandatory)

Do not run manual formatting commands like `gofmt -w <files...>`.
Always run `make format_and_validate` for formatting/lint validation.

## Tool version source of truth (mandatory)

Pinned tool versions must be defined in `internal/tooling/*.go` constants and reused by scripts/docs.
Current source of truth example: `internal/tooling/lint.go` (`GolangCILintVersion`).
When adding new tools, define their pinned versions there instead of duplicating literal versions across files.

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
