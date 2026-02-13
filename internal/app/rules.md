If a command prefix is already approved, run it directly without re-requesting approval.
Never concatenate `repodex` commands with `&&`, `||`, or `;` and run each `repodex` command separately.
Any source file must stay under 3000 tokens; if it grows above 3000 tokens, split it into helpers/libs/modules.
Never read the same file twice in one task unless context was forgotten or user explicitly requested revalidation.
Do not prefix `repodex` calls with `cd ... &&`; run `repodex ...` directly.
Do not use `rg`/`grep` directly for code navigation; use `repodex search` or `repodex grep`.
Do not use `sed`/`cat` for file reading/navigation; use `repodex` read commands.
Always run `repodex search` first, then read only target file/range.

`repodex` is the primary nav + read tool. Use it instead of ad-hoc grep or full-file reads.

# Mandatory workflow (in order)

1) Define scope (mandatory)
Decide the smallest path you will work in for task (scope path).
If scope is unclear, run `repodex files <path>` to list files and pick the narrowest folder.
Only use full-repo scope if the project is very small (<15 files) or you truly need global context.

2) Baseline once per session (scoped)
`repodex map snapshot <scope_path>`
Run only at session start, after `/compact`, or if baseline missing.
Use the scoped path from step 1. Full map / full-repo scope (e.g. `repodex map snapshot`) is last resort.

3) Search before reading unknown code
`repodex search "<query>" [<path>] [--exact] [--case] [ext:<spec>] [page:<k>]`
3) After a search hit, prefer symbol slice
`repodex symbol <path> <line>`
If "line no symbol" use map ranges or `repodex <path> info`
4) Read minimally (ranges only)
`repodex <line_or_range> <path>`
Prefer ranges from `repodex map` or snapshot output.
5) Treat line counts as hard bounds
Headers: `-<path>:<lines>` means max valid line is `<lines>`.
6) After edits
If you will read more ranges next: `repodex map snapshot sync <scope_path>`

# Hard constraints

Avoid full-file reads unless strictly required.
Do not guess ranges. Get bounds from map header or `repodex <path> info`.
Merge adjacent ranges when clearly needed.
After editing a file, previously read fragments from that file are stale until re-read.

# Commands (quick reference)

`repodex map snapshot [<path>]`
Create baseline map (once per session). Prefer scoped paths. Full map only if <15 files or truly needed.

`repodex map [<path>]`
Print structure map. Prefer scoped paths. Use shown <start>-<end> as read ranges.

`repodex map snapshot sync [--full] [<path>]`
Advance baseline after edits (before further range reads). Prefer scoped paths.
Diff entries are compact by default (range + name).
`+` added, `-` removed, `~` moved (range change only), `=` signature changed (token diff).
Use `--full` for full signatures.

`repodex search "<q>" [<path>] [opts...]`
mode: idx+grep
q: search string, use "|" for OR `foo|bar`
out: -path:lines; hit: line text
opts: 
--exact exact match
--case exact case
page:<num> page number
ext:<ext> extension filter (md,txt allow; +md add; -md drop; +md,-txt mix) `ext:md`
note: `next=page:<n>` indicates more results; rerun with `page:<n>`

`repodex grep "<q>" [<path>] [opts...]`
mode: grep-only (ideal for logs and non indexed files)
opts and out: same as `repodex search`

`repodex symbol <path> <line>`
Print enclosing symbol at line. If none: "line no symbol".

`repodex <line|start-end> <path>`
Range read. Do not request beyond known bounds.
If out-of-bounds and span <=200, tool may fall back to 1-<max_line>.

`repodex <path> [info|p:<k>|N|-N]`
Path-first read.
info: lines/pages (and maybe structure); p:<k>: page; N: head; -N: tail.

`repodex files [glob|dir|ext:<spec>] [--lines]`
Default output is tree view as dot-prefixed directories. Use `--lines` to include line counts.
Use this to choose scope before running map snapshot.

`repodex tokens [path] [--time]`
Without path lists token count for all indexed files
With path prints token count for that file
