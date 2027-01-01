Use approved command prefixes directly; do not re-request approval.

`reposuite dex` is the canonical navigation/read surface. `repodex` remains a supported compatibility alias during migration.

## Core rules
- Never chain `reposuite dex` with `&&`, `||`, or `;`. Run one `reposuite dex` command per invocation.
- Do not run `cd ... && reposuite dex ...`; run `reposuite dex ...` directly.
- Keep source files under 3000 tokens; split oversized files into helpers/modules.
- Do not reread the same file in one task unless context is forgotten or user asks to revalidate.
- Do not use `rg`/`grep` for code navigation; use `reposuite dex search`.
- Do not use `sed`/`cat` for file reading/navigation; use `reposuite dex` read commands.
- If a `reposuite dex` command fails with usage/syntax error, do not repeat the same command shape; adjust arguments from the error text (for `map snapshot`/`snapshot sync`, prefer a concrete repo-relative scope path like `internal/app`, not `.`).

## Workflow
1. Define the smallest scope path. Use full repo scope only when truly needed.
2. If target location is unknown, run `reposuite dex search` first.
3. If path/range is already known, read directly (skip search).
4. After search hits, prefer `reposuite dex symbol <path> <line>`.
5. Read minimal ranges: `reposuite dex <line_or_range> <path>`.
6. Treat `-<path>:<lines>` as hard bounds; do not guess ranges.

## Read constraints
- Avoid full-file reads unless strictly required.
- Merge adjacent ranges when needed.
- After editing a file, previously read fragments from that file are stale until reread.
- For paginated search results, continue sequentially with `page:N` and do not use `--reread`; use `--reread` only after file edits that invalidate earlier reads or when context was explicitly forgotten.

## Quick commands
- `reposuite dex map [<path>]` structure map; use ranges shown in output. Compat: `repodex map [<path>]`.
- `reposuite dex search "<q>" [<path...>] [--exact] [--case] [ext:<spec>] [page:<k>]`
  - The query is exactly ONE argument. Always quote multi-word queries: `reposuite dex search "read guard cache"`. Unquoted extra words become path scopes, not query terms — `search readGuard cache` searches for `readGuard` inside path `cache` (usually zero hits).
  - Path examples: `internal` (no trailing `/`), `.` (current directory), `internal/app/tokens.go`.
- `reposuite dex symbol <path> <line>`. Compat: `repodex symbol <path> <line>`.
- `reposuite dex <line|start-end> <path>`. Compat: `repodex <line|start-end> <path>`.
- `reposuite dex <path> [info|p:<k>|N|-N]`. Compat: `repodex <path> [info|p:<k>|N|-N]`.
- `reposuite dex files [glob|dir|ext:<spec>] [--lines]`. Compat: `repodex files [glob|dir|ext:<spec>] [--lines]`.
- `reposuite dex tokens [path] [--time]`. Compat: `repodex tokens [path] [--time]`.
