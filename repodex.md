# Repodex (agents): navigation + issues-only feedback
Repodex is the primary navigation tool for agents in this repo. Prefer it over ad-hoc grep and full file reads.

## Mandatory workflow
1. Define scope (mandatory)
   * Decide the smallest path you will work in for this task (scope path).
   * Only use full-repo scope if the project is very small (<15 files) or you truly need global context.
2. Baseline (once per session, scoped): `repodex map snapshot <scope_path>`
   * Run only at session start, or after /compact, or if baseline is missing.
   * Use the scoped path from step 1. Full map is last resort.
3. Search: `repodex search <query...> [<path>] [--exact] [--case] [ext:<spec>]`
   * File headers now include line counts as `-<path>:<lines>`; you may use `<lines>` as the max line number when forming range reads to avoid out-of-bounds requests (do not infer it from map ranges).
3. Symbol follow-up (after `repodex q`): `repodex symbol <path> <line>`
   * Use the hit line number to fetch the full enclosing symbol with minimal output.
   * If it prints `line no symbol`, fall back to map snapshot ranges or `repodex <path> info`.
4. Read: `repodex <line_or_range> <path>`
   * The first output line is canonical and contains: `>etag=<...> lines<total>`.
   * Treat `lines<total>` as the maximum valid line number for follow-up reads; do not request ranges beyond that total.
   * Do not prepend `repodex <path> info` before a direct path read by default. Use `info` only when you specifically need structure metadata or page counts.
5. Map output: `repodex map`, `repodex map snapshot`, and `repodex map snapshot sync` now print file headers as `-<path>:<lines>`; treat `<lines>` as the authoritative max line for that file when forming ranges. Prefer scoped paths; full map only if <15 files or truly needed.
6. Read reuse gate prep:
   * If you plan to reuse the fragment later, store:
     * `path` (the command argument),
     * `range` (the command argument),
     * `etag` (from the `>etag=` header).
7. Reuse gate (before relying on remembered content):
   * Run `repodex etag <path> <range>` using the same `path` and `range` you stored.
   * If the returned `>etag=` matches the stored `etag`, you may reuse the remembered fragment without rereading.
   * If it does not match, do not reuse the remembered fragment. Reread with `repodex <range> <path>` and update the stored `etag`.
8. Edits: apply changes
   * Any remembered fragments from an edited file are not trustworthy until they pass the reuse gate or are reread.
   * After edits, the agent may run `repodex etag <path> <new_range>` to record fresh `>etag=` values for the new ranges it plans to reuse later.
   * Optional checkpoint: after editing a file, the agent may record `repodex hash <path>` as a file-level checkpoint. If it later needs to rely on multiple remembered fragments from the same file, it may compare the current file hash to the checkpoint to decide whether multiple fragment-level `repodex etag` checks are still necessary. This checkpoint does not replace the reuse gate for any specific fragment unless that fragment was reread.
9. Map: `repodex map snapshot sync <scope_path>` after a batch of edits, right before the next range-based read, or at the start of the next task if edits happened and no snapshot sync was run.
10. Reminder: if you edited files and did not run `repodex map snapshot sync`, start the next task with it before the first range read.
Optional (recommended) rule for fewer reads:
* If you read adjacent ranges (for example `100-200` then `201-300`), treat them as one combined range (`100-300`) and store a single `(range, etag)` tuple for the combined range.

Hard constraints:
* Avoid full file reads unless strictly necessary.
* If you already read and edited a file, do not re-read the full file. Use minimal ranges only when needed to confirm current content.
* Always use `repodex search`/`repodex q` for code search. Use `|` for OR and pass `<path>` positionally (example: `repodex search "FilesLimit|--limit" internal`). Only use other tools (for example `rg`) if `repodex search` cannot answer the query.
* Do not concatenate multiple shell commands with `&&`, `;`, pipes, or subshells when using repodex. Run exactly one repodex command per execution step.
* Do not chain multiple reads speculatively (for example, two or more ranges/files in one command line). Read one targeted range/file, evaluate, then decide the next read.
* When reading with `repodex <range> <path>`, do not exceed known map bounds. If you need adjacent content, request a separate range.
* Before any `repodex <range> <path>`, you must know exact bounds from map snapshot or `repodex <path> info`. No guessing ranges.
* For function or type bodies, use the existing map snapshot entry (or run `repodex map snapshot sync` if stale) and read within that range. Do not read large ad-hoc slices.
* Do not run `repodex map snapshot` more than once per session unless baseline is missing or after /compact.
* Do not start a new baseline for each subtask; baseline is per session.
* Do not run `repodex map snapshot sync` after every small edit. Run it once after a batch of edits, right before the next range-based read, or at the start of the next task if edits happened and no snapshot sync was run.
* After completing a task, run `make install` (do this proactively without prompting).
* For Go tests, use `make test` only. Do not run `go test ./...` directly.
* When adding a new top-level command, add it to the explicit-command list used by path reads (so `repodex <command>` is not misparsed as a path read).

## Map snapshot (mandatory)
Important:
* `repodex map snapshot` is a baseline reset. Use it only when baseline is missing, or at session start, or after `/compact`.
* Do not run `repodex map snapshot` before every subtask in the same session. Keep the existing baseline.
* If you just want fresh ranges, do not re-baseline. Use `repodex map snapshot sync` after edits and only when you need fresh ranges; it advances the existing baseline and preserves continuity.
* Optional `<path>` limits scope. Prefer scoped paths; full map only if <15 files or truly needed.

When to run:
* Start of session (or after `/compact`, or if baseline is missing): `repodex map snapshot <scope_path>`
* After a batch of edits, right before range-based reads: `repodex map snapshot sync <scope_path>`
* Start of the next task if edits happened in the previous task and no snapshot sync was run: `repodex map snapshot sync <scope_path>`

Notes:
* If baseline is missing, `snapshot sync` creates it and prints nothing (no diff).
* After printing a non-empty diff, `snapshot sync` replaces the baseline with the current map (baseline advances).

Diff format:
* Map output now prints file headers as `-<path>:<lines>` where `<lines>` is the total line count.
* `@@ -<path>` starts a section for a changed file (path only, line count omitted). If line counts change, the diff includes `lines=<n>` entries.
* `- <range> <kind> <name>` means the baseline had this entry, current map does not.
* `+ <range> <kind> <name>` means this entry appears in the current map.
* `~ <range> <kind> <name>` means the entry moved (range changed, signature unchanged).
* `= <range> <kind> <name> +<token> -<token>` means the signature changed (token diff).
* Diff entries are compact by default (range + name). Use `repodex map snapshot sync --full` to show full signatures.
* File removed: only `- ...` lines. File added: only `+ ...` lines.

Meaning of `<start>-<end>`:
* Line range of the declaration in that file (start line to end line). Single-line entries may render as `N` (no dash).
* Use it as a ready-to-fetch range: `repodex <start>-<end> <path>`.

## Search (`repodex search` / `repodex q`)
Query:
- The query is the first argument after `search`/`q`. Multi-word queries must be quoted.
- Use `|` inside the query for OR (example: `"FilesLimit|--limit|FilesExtProvided"`).
 Tail args:
 - Modifiers: `--exact` = exact identifier match (no substrings), `--case` = case-sensitive (default is case-insensitive)
- Extension filter: `ext:<spec>` controls which extensions are searched (default behavior unchanged unless provided)
- Path filter: positional `<path>` limits results to the path prefix
- Page: `p:<k>` selects page `k` (default is page 1)
- `sections` enables `>idx`/`>grep` section headers (default is no section headers)
Example:
`repodex search "FilesExtProvided" internal/cli`

`ext:<spec>` rules:
- only: `ext:md` or `ext:md,txt`
- modify default: `ext:+md` (add), `ext:-md` (exclude), combine: `ext:+md,-txt`
- `md` and `.md` are treated the same
- `ext:` is a tail token, put it at the end

Output interpretation:
- Header: `>hits=<N> [next=page:<k>]` where `next=` appears only if more results remain after the current page (rerun with `page:<k>` or `p:<k>`).
- Sections (only with `sections`): `>idx a-b/total` and `>grep a-b/total` (or `0/total` when a page shows none, `0/0` when total is zero).
- Results are grouped by file header `-<path>:<lines>` where `<lines>` is the total line count for that file. When sections are disabled and both idx/grep have entries, a `~` line separates the streams.
- Each file header appears once, followed by one or more `<line><sep><text>` hits (`sep` is `lines_separator`, default space).
- Use the line as a pointer and rely on map snapshot ranges for full symbol reads.

## Grep (`repodex grep`)
Grep-only search (no index).
Notes:
- For logs or non-indexed files use `repodex grep`, not `rg`.

## Read (`repodex <range> <path>`)
Examples: `repodex 61 internal/app/app.go`, `repodex 688-721 internal/app/app.go`
Rules:
- Fetch only what you need for the next decision.
- Prefer ranges from the map snapshot output.
- When a symbol range exists in the map snapshot, use it as the bounds and slice only what you need inside it.
- Use single-line reads to confirm details.
- Output prepends `>etag=<hex> lines<total>` when `enable_etag_in_headers` is true; otherwise `>lines<total>`.
- Treat `lines<total>` as the maximum valid line number for follow-up reads; do not request ranges beyond that total.
- Out-of-bounds fallback: if the requested span is <= 200 lines, output `1-<max_line>` instead of an error. If span > 200, output `run `repodex <path>`; range>200`.
- Line numbering uses `lines_separator` (default space).

## Symbol (`repodex symbol <path> <line>`)
Use to fetch the full enclosing symbol (function, method, type, interface) around a specific line with minimal output.
Rules:
- Prefer this immediately after `repodex q` when you have a hit line number.
- Output is only numbered lines for the symbol range, with no headers.
- If there is no enclosing symbol, output is exactly `line no symbol`.

## Path-first read (`repodex <path> [info|p:<k>|N|-N]`)
Use when you already know the file path.
Header (default): `>lines<T> out<ranges> [next=p:<k>]` (if `next=` is present, rerun with `p:<k>`).
Header (`info`): format `lines<num> pages<num>` by default; when file hashes are enabled it becomes `lines<num> <hash> pages<num>`. Structure lines follow when available; output is compact and single-line ranges may be compressed.
Rules:
- Prefer a single read command for the immediate need. Avoid `repodex <path> info && repodex <path>` unless `info` output is required for a concrete next step.

Example of the header followed by structure lines:
```
lines313 87c834023b63eddc pages2
13 type PHPStructureExtractor
15-20 type openBlock
```

Examples:
- `repodex task.md` (same as `p:1`)
- `repodex task.md info`
- `repodex task.md p:2`
- `repodex task.md 50` (head-only)
- `repodex task.md -50` (tail-only)

## ETag (`repodex etag <path> <range>`)
Use to validate a specific file fragment without re-reading it.
Output is a single 16-hex line.

## Hash (`repodex hash <path>`)
Use to confirm a file has not changed since the last read or edit.
Output is a single hex hash line.

## Rules (`repodex rules`)
Print the embedded rules text.

## Files (`repodex files`)
Examples: `repodex files`, `repodex files internal/**/*.go`, `repodex files internal/profile`, `repodex files ext:go,md`, `repodex files --lines`, `repodex files --full`
Notes:
- If a single path argument is a directory, it expands to `<dir>/**`.
- Default output is tree view with a `DOTS:DEPTH FOLDER` header.
  - Directories are shown as dot-prefixed depth lines (e.g. `. app`, `.. src`).
  - Files are listed under their parent directory with `<filename>` (add `--lines` for `<line_count><sep><filename>`).
- Use `--full` for legacy output grouped by `INDEX` and `OTHER`; add `--lines` to include `<line_count><sep><path>` (sorted by line count asc, then path asc).
- `--tree` forces tree output (same as default).
- `--full` and `--tree` are mutually exclusive.
- Direct path and fallback name matches include out-of-scope files in `OTHER` (filtered by `.gitignore`) when using `--full`.

## Tokens (`repodex tokens [path] [--time]`)
Use to report token counts for indexed files only.
Notes:
- No path: list all indexed files.
- File path: print a single token count line (even if the file is out-of-scope).
- Directory path: list files under that prefix.
- Uses `o200k_base`; list output approximates files under 256 bytes as `bytes/3.25`.
- Direct file counts are exact (no approximation), even for small files.
- Binary/non-UTF8 files are skipped.
- List output format is `<count><sep><path>` sorted by count (desc), then path (asc).
- `--time` appends `> exec time : <secs>s` as the last line.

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
