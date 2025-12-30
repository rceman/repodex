# Repodex (agents): navigation + issues-only feedback

Repodex is the primary navigation tool for agents in this repo. Prefer it over ad-hoc grep and full file reads.

## Mandatory workflow

1) Search: `repodex q <query...> [top_k] [dec|use] [w] [cc] [ext:<spec>]`
2) Read:   `repodex <line_or_range> <path>`
3) Edits:  `repodex sync`

Hard constraints:
- Avoid full file reads unless strictly necessary.
- Avoid ad-hoc ripgrep/grep by default.
- After completing a task, run `make install`.
- For Go tests, use `make test` only. Do not run `go test ./...` directly.

## Search (`repodex q`)

Tail args:
- `p:<n>` (optional trailing page): fetch page `n` (default is `p:1`)
- Filters (Go): `dec` = declarations only, `use` = call sites only
- Modifiers: `w` = exact identifier match (no substrings), `cc` = case-sensitive (default is case-insensitive)
- Backend: `idx` = indexed results only, `grep` = literal scan only
- Extension filter: `ext:<spec>` controls which file extensions are searched (does not change default behavior unless provided)

Notes:
- `repodex q` uses a fixed page size of 5; trailing numeric top_k is not supported.

### `ext:<spec>` rules

Only-mode (search only these extensions):
- `ext:md`
- `ext:md,txt`

Modify default extensions:
- `ext:+md`   add `md` to default search
- `ext:-md`   exclude `md` from default search
- combine: `ext:+md,-txt`

Notes:
- Extensions can be written as `md` or `.md` (treated the same).
- `ext:` is a tail token. Put it at the end of the command.

Common patterns (add `cc` for case-sensitive):
- `repodex q Parse dec w` — declarations only
- `repodex q Parse use w` — usages only
- `repodex q Parse` — broad search (fixed topk=5 per page)
- Docs search: add `ext:md` to focus on documentation, example `repodex q "repodex files" ext:md`

Docs/examples (explicit):
- `repodex q usage ext:md` — search only markdown files
- `repodex q usage ext:+md` — search default code + markdown

Output interpretation:
- Results are grouped by path (`-<path>`).
- Hits may include `start-end: ...` or `start-end@line: ...`.
- Treat `start-end` as ready-to-fetch. Fetch that range first (example: `repodex <start-end> internal/app/app.go`).
- Hybrid `repodex q` output prints `>idx <shown>/<total>` then `>grep <shown>/<total>`.
- `next=p:<n>` appears only in the first header line when more pages exist; use `p:<n>` to paginate.

## Read (`repodex <range> <path>`)

Examples:
- `repodex 61 internal/app/app.go`
- `repodex 688-721 internal/app/app.go`

Rules:
- Fetch only what you need for the next decision.
- Prefer scope ranges (start-end) from search output.
- Use single-line fetch to confirm exact details.

## Structure (`repodex structure <path>`)

Use when you want a quick, compact symbol map for a single file.

Output format:
- One line per entry: `<start>-<end>: <signature>`
- Entries include top-level Go `type` declarations plus functions and methods.
- Entries are sorted by start line, then name, then signature.

Notes:
- If signatures are long, parameters are shortened with `…` inside the parentheses.
- For `struct`/`interface` types, the body is summarized and ends with `… }`.

## Path-first read (`repodex <path> [p:<k>|N|-N]`)

Use when you already know the file path.

Header notes:
- Header format: `>lines=<T> out=<ranges> [next=p:<k>]`.
- If the header contains `next=p:<num>`, the file is not fully visible.
- To continue, rerun the same path-first read with `p:<num>` (example: `p:2`).

Examples:
- `repodex task.md` (preview: head 100 and tail 100, same as `p:1`)
- `repodex task.md p:2` (first continuation page with skip markers)
- `repodex task.md 50` (head-only)
- `repodex task.md -50` (tail-only)

## Files (`repodex files`)

List indexed paths without a filesystem scan.

Examples:
- `repodex files`
- `repodex files internal/**/*.go`
- `repodex files --ext go,md --limit 50`

## Feedback (issues-only, append-only)

File: `repodex_feedback.md`

When to write:
- If you used repodex and encountered any issue, append ONE entry before finishing.
- If you used repodex and had no issues, do not add an entry.

Template:
```
- Task: <task id or short description>
- Timestamp: <ISO 8601 or local date/time>
- Cmd (exact):
    - <repodex command 1>
    - <repodex command 2>
- Issues:
    - <concrete symptom>
- Improvements:
    - <actionable request>
```
