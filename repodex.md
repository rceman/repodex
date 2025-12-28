# Repodex (agents): navigation + issues-only feedback

Repodex is the primary navigation tool for agents in this repo. Prefer it over ad-hoc grep and full file reads.

## Mandatory workflow

1) Search: `repodex q <query...> [top_k] [dec|use] [w] [cc]`
2) Read:   `repodex <line_or_range> <path>`
3) Edits:  `repodex sync`

Hard constraints:
- Avoid full file reads unless strictly necessary.
- Avoid ad-hoc ripgrep/grep by default.

## Search (`repodex q`)

Tail args:
- `top_k` (optional trailing int): increase if too few results (example: `15`)
- Filters (Go): `dec` = declarations only, `use` = call sites only
- Modifiers: `w` = exact identifier match (no substrings), `cc` = case-sensitive (default is case-insensitive)

Common patterns (add `cc` for case-sensitive):
- `repodex q Parse dec w` — declarations only
- `repodex q Parse use w` — usages only
- `repodex q Parse` (or `repodex q Parse 15`) — broad search

## Read (`repodex <range> <path>`)

Examples:
- `repodex 61 internal/app/app.go`
- `repodex 688-721 internal/app/app.go`

Rules:
- Fetch only what you need for the next decision.
- Prefer scope ranges (start-end) from search output.
- Use single-line fetch to confirm exact details.

## Output interpretation

- Results are grouped by path (`-<path>`).
- Hits may include `start-end: ...` or `start-end@line: ...`.
- Treat `start-end` as ready-to-fetch. Fetch that range first (example: `repodex <start-end> internal/app/app.go`).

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

Append only. Never rewrite history.
