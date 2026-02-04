`repodex` is the primary nav + read tool. Use it instead of ad-hoc grep or full-file reads.

# Mandatory workflow (in order)

1) Baseline once per session
`repodex map snapshot`
Run only at session start, after `/compact`, or if baseline missing.
2) Search before reading unknown code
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
If you will read more ranges next: `repodex map snapshot sync`

# Hard constraints

Avoid full-file reads unless strictly required.
Do not guess ranges. Get bounds from map header or `repodex <path> info`.
Merge adjacent ranges when clearly needed.
After editing a file, previously read fragments from that file are stale until re-read.

# Commands (quick reference)

`repodex map snapshot`
Create baseline map (once per session).

`repodex map [format:compact|format:original]`
Print structure map. Use shown <start>-<end> as read ranges.

`repodex map snapshot sync`
Advance baseline after edits (before further range reads).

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

`repodex files [glob|dir|ext:<spec>]`
Default output is tree view as dot-prefixed directories. dots=depth of directory.

`repodex tokens [path] [--time]`
Without path lists token count for all indexed files
With path prints token count for that file
