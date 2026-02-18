Use approved command prefixes directly; do not re-request approval.

`repodex` is the primary navigation/read tool.

## Core rules
- Never chain `repodex` with `&&`, `||`, or `;`. Run one `repodex` command per invocation.
- Do not run `cd ... && repodex ...`; run `repodex ...` directly.
- Keep source files under 3000 tokens; split oversized files into helpers/modules.
- Do not reread the same file in one task unless context is forgotten or user asks to revalidate.
- Do not use `rg`/`grep` for code navigation; use `repodex search` / `repodex grep`.
- Do not use `sed`/`cat` for file reading/navigation; use `repodex` read commands.

## Workflow
1. Define the smallest scope path. Use full repo scope only when truly needed.
2. Baseline once per session: `repodex map snapshot <scope_path>`.
3. If target location is unknown, run `repodex search` first.
4. If path/range is already known, read directly (skip search).
5. After search hits, prefer `repodex symbol <path> <line>`.
6. Read minimal ranges: `repodex <line_or_range> <path>`.
7. Treat `-<path>:<lines>` as hard bounds; do not guess ranges.
8. After edit batches (before next range reads): `repodex map snapshot sync <scope_path>`.

## Read constraints
- Avoid full-file reads unless strictly required.
- Merge adjacent ranges when needed.
- After editing a file, previously read fragments from that file are stale until reread.
- For paginated search results, continue sequentially with `page:N` and do not use `--reread`; use `--reread` only after file edits that invalidate earlier reads or when context was explicitly forgotten.

## Quick commands
- `repodex map snapshot [<path>]` baseline map (once per session).
- `repodex map [<path>]` structure map; use ranges shown in output.
- `repodex map snapshot sync [--full] [<path>]` refresh baseline after edits.
- `repodex search "<q>" [<path...>] [--exact] [--case] [ext:<spec>] [page:<k>]`
  - Path examples: `internal` (no trailing `/`), `.` (current directory), `internal/app/tokens.go`.
- `repodex grep "<q>" [<path...>] [--exact] [--case] [ext:<spec>] [page:<k>]`
- `repodex symbol <path> <line>`
- `repodex <line|start-end> <path>`
- `repodex <path> [info|p:<k>|N|-N]`
- `repodex files [glob|dir|ext:<spec>] [--lines]`
- `repodex tokens [path] [--time]`
