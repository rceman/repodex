# Repodex (agents): navigation + issues-only feedback
Repodex is the primary navigation tool for agents in this repo. Prefer it over ad-hoc grep and full file reads.

## Mandatory workflow
1) Baseline: `repodex map snapshot` (start of session or after /compact)
2) Search: `repodex q <query...> [dec|use] [w] [cc] [ext:<spec>]`
3) Read: `repodex <line_or_range> <path>`
4) Edits: apply changes
5) Map: `repodex map snapshot sync` only when you need fresh ranges for range-based reads after edits
6) Index: `repodex sync` before the next search (`repodex q`) after edits (only if you plan to search again)

Hard constraints:
- Avoid full file reads unless strictly necessary.
- Avoid ad-hoc ripgrep/grep by default.
- Before any post-edit search (`repodex q`), run `repodex sync` to refresh the index.
- Do not run `repodex map snapshot sync` after every small edit. Run it once after a batch of edits and only when you need fresh ranges.
- After completing a task, run `make install`.
- For Go tests, use `make test` only. Do not run `go test ./...` directly.

## Map snapshot (mandatory)
Agents must use snapshot commands only:
- `repodex map snapshot` prints the current map and sets it as baseline
- `repodex map snapshot sync` prints a one-time diff vs the baseline, then advances the baseline

What you get:
- `repodex map snapshot` outputs the full, current map for all files with every symbol and its `<start>-<end>` range.
- Use those ranges directly with `repodex <start>-<end> <path>` to read a symbol without searching.
  - Example: after snapshot, if you see `58-247: func Run(args []string) int` under `-internal/app/app.go`, read it with `repodex 58-247 internal/app/app.go`.
- If a symbol range is available from the map, treat it as the bounds. You may read a smaller slice inside those bounds to save tokens (e.g., first 20 lines, or a tight sub-range), but do not go outside or guess bounds.
  - Template: `repodex <start>-<start+N> <path>` to get the opening, or `repodex <midStart>-<midEnd> <path>` for a focused block, then expand only if needed.

When to run:
- Start of session (or after /compact): `repodex map snapshot`
- After a batch of edits, right before range-based reads: `repodex map snapshot sync`

Notes:
- If there is no baseline yet, `snapshot sync` creates it and prints nothing.
- There is no `snapshot show` command by design.
- After printing a non-empty diff, `snapshot sync` replaces the baseline with the current map.

Diff format:
- `@@ -<path>` starts a section for a changed file
- `- <entryLine>` means the baseline had this exact entry line, current map does not
- `+ <entryLine>` means this exact entry line appears in the current map
- File removed: only `- ...` lines. File added: only `+ ...` lines.

Meaning of `<start>-<end>`:
- Line range of the declaration in that file (start line to end line).
- Use it as a ready-to-fetch range: `repodex <start>-<end> <path>`.

### Example (illustrative)
Snapshot:
```
-internal/app/demo.go
58-229: func Run(args []string) int
-internal/app/banana.go
15-41: func runFiles(root string, limit int) error
```

Current map:
```
-internal/app/demo.go
58-240: func Run(args []string) int
325-352: func precomputed(entry cachex.CacheEntry) error
-internal/app/banana.go
15-41: func runFiles(root string, limit int) error
```

Then `repodex map snapshot sync` prints:
```
@@ -internal/app/demo.go
- 58-229: func Run(args []string) int
+ 58-240: func Run(args []string) int
+ 325-352: func precomputed(entry cachex.CacheEntry) error
```

## Search (`repodex q`)
Tail args:
- Filters (Go): `dec` = declarations only, `use` = call sites only
- Modifiers: `w` = exact identifier match (no substrings), `cc` = case-sensitive (default is case-insensitive)
- Extension filter: `ext:<spec>` controls which extensions are searched (default behavior unchanged unless provided)

`ext:<spec>` rules:
- only: `ext:md` or `ext:md,txt`
- modify default: `ext:+md` (add), `ext:-md` (exclude), combine: `ext:+md,-txt`
- `md` and `.md` are treated the same
- `ext:` is a tail token, put it at the end

Output interpretation:
- Results are grouped by file header `-<path>`.
- Hit ranges can look like `start-end: ...` or `start-end@line: ...`.
- Treat `start-end` as ready-to-fetch: `repodex <start-end> <path>`.

## Read (`repodex <range> <path>`)
Examples: `repodex 61 internal/app/app.go`, `repodex 688-721 internal/app/app.go`
Rules:
- Fetch only what you need for the next decision.
- Prefer scope ranges from search or from the map snapshot output.
- When a symbol range exists in the map snapshot, use it as the bounds and slice only what you need inside it.
- Use single-line reads to confirm details.

## Path-first read (`repodex <path> [p:<k>|N|-N]`)
Use when you already know the file path.
Header: `>lines=<T> out=<ranges> [next=p:<k>]` (if `next=` is present, rerun with `p:<k>`).

Examples:
- `repodex task.md` (same as `p:1`)
- `repodex task.md p:2`
- `repodex task.md 50` (head-only)
- `repodex task.md -50` (tail-only)

## Files (`repodex files`)
Examples: `repodex files`, `repodex files internal/**/*.go`, `repodex files --ext go,md --limit 50`

## Feedback (issues-only, append-only)
File: `repodex_feedback.md`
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
