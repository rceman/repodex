# repodex

Small CLI for indexing TypeScript/TSX or Go codebases and serving simple search/fetch operations.

## CLI

- `repodex init [--force]` - create `.repodex/` with default config and ignore (auto-detects profiles when possible).
- `repodex status [--json]` - show whether the index exists and if it is dirty.
- `repodex rules` - print the bundled rules/help text.
- `repodex update` - update the repodex binary from its build source (if known), then refresh the index.
- `repodex search <query...> [<path>] [--exact] [--case] [ext:<spec>] [page:<k>]` - run ranked keyword search (alias: `repodex q`).
- `repodex grep <query...> [<path>] [--exact] [--case] [ext:<spec>] [page:<k>]` - grep-only search (no index).
- `--exact` matches whole identifiers only, `--case` matches case (default is case-insensitive substring).
  - Example: `repodex search Parse --exact --case ext:go internal/app`
- `repodex files [glob] [ext:go,md] [--lines]` - list files grouped by INDEX/OTHER with optional filtering (direct path or fallback name matches can include out-of-scope files; OTHER respects `.gitignore`). Lines are hidden by default; pass `--lines` to include counts.
- `repodex tokens [path] [--time]` - list token counts for indexed files (direct file path prints a single count even if out-of-scope; directory path filters by prefix). Uses `o200k_base`; list output approximates files under 256 bytes as `bytes/3.25`, binary/non-UTF8 files are skipped. `--time` appends `> exec time : <secs>s` as the last line.
- `repodex <line_or_range> <path> [--json]` - fetch file lines for a single range (plain output prepends `>etag=<hex> lines<total>` when enabled, otherwise `>lines<total>`). Line numbering uses `lines_separator` (default space). If the range exceeds file length and the span is <= 200, it returns `1-<max_line>`. For spans > 200, it prints `run `repodex <path>`; range>200`.
- `repodex <path> [info|p:<k>|N|-N]` - read a known file path directly with header-only info, preview, paging, head-only, or tail-only output (default header shows `out` ranges and optional `next=p:<k>`; `info` outputs `lines<num> pages<num>` or `lines<num> <hash> pages<num>` when enabled, followed by compact structure lines when available).
- `repodex symbol <path> <line>` - print the full enclosing symbol for a line (minimal numbered lines only, or `line no symbol`).
- `repodex etag <path> <line_or_range>` - print a short ETag for the resolved range (single line, 16-hex).
- `repodex hash <path>` - print a stable hash for a file (single line, hex).
- `repodex mem init [--name <name>]` - register/update global mem context for current repo/worktree.
- `repodex mem whoami` - print resolved mem context for current working directory.
- `repodex mem path` - print absolute mem DB path (single line).

## Profiles

Supported profiles: `typescript`, `ts_js`, `svelte`, `go`, `php`, `python`, `rust`, `node`. `repodex init` auto-detects profiles based on repo contents when possible.

## Troubleshooting

- If GoLand/IntelliJ shows module errors like "build constraints exclude all the Go files" for dependencies (for example `tiktoken-go`) while CLI builds are fine, use `File -> Invalidate Caches / Restart` and wait for reindex.

## Tooling

- `make install` bootstraps `golangci-lint` into `.repodex/bin`.
- Pinned version source of truth: `internal/tooling/lint.go` (`GolangCILintVersion`).

## Config

- `.repodex.json` supports optional overrides:
- `preview_allow`: list of file or directory paths to allow for preview/index/search/map/info/files even if ignored.
- `structure_format`: `original` or `compact` structure line format for `repodex map` and `repodex <path> info` output (defaults to `compact`).
- `enable_file_hash_in_headers`: include file hash in `repodex <path> info` headers (default false).
- `enable_etag_in_headers`: include etag in `repodex <range> <path>` headers (default false).
- `lines_separator`: separator between line numbers and line content (default single space).
- `map_single_line_no_range`: when true, render structure/map entries as `N entry` (single-line) or `N-M entry` (multi-line) with no colon separator (default true).
- `map_svelte_show_groups`: include SCRIPT/HTML/CSS headers in Svelte map output (default true).
- `map_svelte_tag_attr_filter`: allowlist for Svelte HTML tag attrs in map output (default `["id","class","on:*"]`).
- `map_svelte_component_attr_filter`: allowlist for Svelte component attrs; empty means allow all.
- `map_svelte_component_expr_policy`: `all` or `literal_only` for component attr expressions (default `literal_only`).
- `map_svelte_event_value_separator`: joiner between event name and handler (default ".").
- `map_svelte_html_show_event_value`: show handler value in event tokens (default true).
- `map_handler_qualifier`: `full`, `tail`, or `drop_prefix` for event handler values (default `full`).

## Mem

- DB location:
  - if `XDG_STATE_HOME` is set: `$XDG_STATE_HOME/repodex/mem.db`
  - otherwise: `~/.local/state/repodex/mem.db`

- Stable output keys for `repodex mem init`:
  - `project`, `root`, `remote`, `default_branch`, `current_branch`, `branch_key`, `scope_default`, `db`

- Stable output keys for `repodex mem whoami`:
  - `project`, `root`, `worktree`, `remote`, `default_branch`, `current_branch`, `branch_key`, `detached`, `scope_default`, `db`
