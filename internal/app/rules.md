`repodex` is the primary nav + read tool. Use it instead of ad-hoc grep or full-file reads.

After reading these rules, run `repodex sync` now to align the index.

Mandatory workflow (in order)
  1) Index sync
     run `repodex sync` immediately after reading this file (first action in session).
  2) Baseline once per session
     `repodex map snapshot`
     Run only at session start, after `/compact`, or if baseline missing.
  3) Search before reading unknown code
     `repodex q "<query>" [dec|use] [w] [cc] [in:<path>] [ext:<spec>] [p:<k>] [sections]`
  4) After a search hit, prefer symbol slice
     `repodex symbol <path> <line>`
     If "line no symbol" use map ranges or `repodex <path> info`
  5) Read minimally (ranges only)
     `repodex <line_or_range> <path>`
     Prefer ranges from `repodex map` or snapshot output.
  6) Treat line counts as hard bounds
     Headers: `-<path>:<lines>` means max valid line is `<lines>`.
  7) After edits
     After all edits, run `repodex sync` to keep the index in sync.
     If you will read more ranges next: `repodex map snapshot sync`
     If you will search after edits: `repodex sync` before `repodex q`

Hard constraints
  Avoid full-file reads unless strictly required.
  Do not guess ranges. Get bounds from map header or `repodex <path> info`.
  Merge adjacent ranges when clearly needed.
  After editing a file, previously read fragments from that file are stale until re-read.

Commands (quick reference)

  `repodex map snapshot`
    Create baseline map (once per session).

  `repodex map [format:compact|format:original]`
    Print structure map. Use shown <start>-<end> as read ranges.

  `repodex map snapshot sync`
    Advance baseline after edits (before further range reads).

  `repodex q "<query>" [tail tokens...]`
    Search. Output groups by -<path>:<lines>; hits are line + text.
    dec: decl only (Go) use: call sites (Go)
    w: exact identifier cc: case-sensitive
    in:<path>: path prefix filter
    p:<k>: page
    sections: print >idx/>grep headers
    ext:<spec>: ext filter (tail token)
      ext:md or ext:md,txt
      ext:+md add, ext:-md exclude, ext:+md,-txt combine
      md and .md equivalent

  `repodex symbol <path> <line>`
    Print enclosing symbol at line. If none: "line no symbol".

  `repodex <line|start-end> <path>`
    Range read. Do not request beyond known bounds.
    If out-of-bounds and span <=200, tool may fall back to 1-<max_line>.

  `repodex <path> [info|p:<k>|N|-N]`
    Path-first read.
    info: lines/pages (and maybe structure); p:<k>: page; N: head; -N: tail.

  `repodex files [glob|dir|ext:<spec>]`
    List files with line counts as first part, grouped under `INDEX` as indexed and `OTHER` as out-of-scope

  `repodex tokens [path] [--time]`
    Without path lists token count for all indexed files
    With path prints token count for that file

  `repodex sync`
    Refresh search index after edits (run before `repodex q`).
