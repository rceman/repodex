Use approved command prefixes directly; do not re-request approval.

`repodex` is the primary navigation/read tool.

## Core rules
- Never chain `repodex` with `&&`, `||`, or `;`. Run one `repodex` command per invocation.
- Do not run `cd ... && repodex ...`; run `repodex ...` directly.
- Keep source files under 3000 tokens; split oversized files into helpers/modules.
- Do not reread the same file in one task unless context is forgotten or user asks to revalidate.
- Do not use `rg`/`grep` for code navigation; use `repodex search`.
- Do not use `sed`/`cat` for file reading/navigation; use `repodex` read commands.
- If a `repodex` command fails with usage/syntax error, do not repeat the same command shape; adjust arguments from the error text (for `map snapshot`/`snapshot sync`, prefer a concrete repo-relative scope path like `internal/app`, not `.`).

## Workflow
1. Define the smallest scope path. Use full repo scope only when truly needed.
2. Baseline once per session: `repodex map snapshot <rel_scope_path>`.
3. If target location is unknown, run `repodex search` first.
4. If path/range is already known, read directly (skip search).
5. After search hits, prefer `repodex symbol <path> <line>`.
6. Read minimal ranges: `repodex <line_or_range> <path>`.
7. Treat `-<path>:<lines>` as hard bounds; do not guess ranges.
8. After edit batches (before next range reads): `repodex map snapshot sync <rel_scope_path>`.

## Read constraints
- Avoid full-file reads unless strictly required.
- Merge adjacent ranges when needed.
- After editing a file, previously read fragments from that file are stale until reread.
- For paginated search results, continue sequentially with `page:N` and do not use `--reread`; use `--reread` only after file edits that invalidate earlier reads or when context was explicitly forgotten.

## Quick commands
- `repodex map snapshot [<rel_scope_path>]` baseline map (once per session; prefer concrete repo-relative paths like `internal/app`, not `.`).
- `repodex map [<path>]` structure map; use ranges shown in output.
- `repodex map snapshot sync [--full] [<rel_scope_path>]` refresh baseline after edits (prefer concrete repo-relative paths like `internal/app`, not `.`).
- `repodex search "<q>" [<path...>] [--exact] [--case] [ext:<spec>] [page:<k>]`
  - Path examples: `internal` (no trailing `/`), `.` (current directory), `internal/app/tokens.go`.
- `repodex symbol <path> <line>`
- `repodex <line|start-end> <path>`
- `repodex <path> [info|p:<k>|N|-N]`
- `repodex files [glob|dir|ext:<spec>] [--lines]`
- `repodex tokens [path] [--time]`
