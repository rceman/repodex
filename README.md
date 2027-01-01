# repodex

Small CLI for indexing TypeScript/TSX or Go codebases and serving simple search/fetch operations.

Canonical user-facing namespace during migration: `reposuite dex ...`.
Compatibility alias during migration: `repodex ...`.

Command mapping examples:
- `reposuite dex search ...` -> `repodex search ...`
- `reposuite dex files ...` -> `repodex files ...`
- `reposuite dex tokens ...` -> `repodex tokens ...`
- `reposuite dex map ...` -> `repodex map ...`

## CLI

- `reposuite dex init [--force]` - create `.repodex/` with default config and ignore (compat: `repodex init`; auto-detects profiles when possible).
- `reposuite dex rules` - print the bundled rules/help text (compat: `repodex rules`).
- `reposuite dex update` - reinstall the repodex binary from its build source (if known; compat: `repodex update`).
- `reposuite dex search "<query>" [<path>...] [--exact] [--case] [ext:<spec>] [page:<k>]` - run ranked keyword search (alias: `reposuite dex q`; compat: `repodex search`, `repodex q`). The query is ONE argument: quote multi-word queries (`search "read guard cache"`). Unquoted extra words are path scopes, not query terms.
- `reposuite dex grep <query...> [<path>] [--exact] [--case] [ext:<spec>] [page:<k>]` - grep-only search (no index; compat: `repodex grep`).
- `--exact` matches whole identifiers only, `--case` matches case (default is case-insensitive substring).
  - Example: `reposuite dex search Parse --exact --case ext:go internal/app`
- `reposuite dex files [glob] [ext:go,md] [--lines]` - list files grouped by INDEX/OTHER with optional filtering (compat: `repodex files`; direct path or fallback name matches can include out-of-scope files; OTHER respects `.gitignore`). Lines are hidden by default; pass `--lines` to include counts.
- `reposuite dex tokens [path] [--time]` - list token counts for indexed files (compat: `repodex tokens`; direct file path prints a single count even if out-of-scope; directory path filters by prefix). Uses `o200k_base`; list output approximates files under 256 bytes as `bytes/3.25`, binary/non-UTF8 files are skipped. `--time` appends `> exec time : <secs>s` as the last line.
- `reposuite dex <line_or_range> <path> [--json]` - fetch file lines for a single range (compat: `repodex <line_or_range> <path>`; plain output prepends `>etag=<hex> lines<total>` when enabled, otherwise `>lines<total>`). Line numbering uses `lines_separator` (default space). If the range exceeds file length and the span is <= 150, it returns `1-<max_line>`. For spans > 150, it prints `run `reposuite dex <path>`; range>150`.
- `reposuite dex <path> [info|p:<k>|N|-N]` - read a known file path directly with header-only info, preview, paging, head-only, or tail-only output (compat: `repodex <path> ...`; default header shows `out` ranges and optional `next=p:<k>`; `info` outputs `lines<num> pages<num>` or `lines<num> <hash> pages<num>` when enabled, followed by compact structure lines when available).
- `reposuite dex symbol <path> <line>` - print the full enclosing symbol for a line (compat: `repodex symbol`; minimal numbered lines only, or `line no symbol`).
- `reposuite dex etag <path> <line_or_range>` - print a short ETag for the resolved range (compat: `repodex etag`; single line, 16-hex).
- `reposuite dex hash <path>` - print a stable hash for a file (compat: `repodex hash`; single line, hex).

## Profiles

Supported profiles: `typescript`, `ts_js`, `svelte`, `go`, `php`, `python`, `rust`, `node`. `reposuite dex init` auto-detects profiles based on repo contents when possible; `repodex init` remains supported during migration.

## Troubleshooting

- If GoLand/IntelliJ shows module errors like "build constraints exclude all the Go files" for dependencies (for example `tiktoken-go`) while CLI builds are fine, use `File -> Invalidate Caches / Restart` and wait for reindex.

## Config

- `.repodex.json` supports optional overrides:
- `preview_allow`: list of file or directory paths to allow for preview/index/search/map/info/files even if ignored.
- `structure_format`: `original` or `compact` structure line format for `repodex map` and `repodex <path> info` output (defaults to `compact`).
- `enable_file_hash_in_headers`: include file hash in `repodex <path> info` headers (default false).
- `enable_etag_in_headers`: include etag in `repodex <range> <path>` headers (default false).
- `lines_separator`: separator between line numbers and line content (default single space).
- `read_guard_timeout_seconds`: dedupe window for repeated read output warnings; if same command returns same content within this timeout, repodex prints a reread warning unless `--reread` is passed (default `120`, valid range `1..3600`).
- `map_single_line_no_range`: when true, render structure/map entries as `N entry` (single-line) or `N-M entry` (multi-line) with no colon separator (default true).
- `map_svelte_show_groups`: include SCRIPT/HTML/CSS headers in Svelte map output (default true).
- `map_svelte_tag_attr_filter`: allowlist for Svelte HTML tag attrs in map output (default `["id","class","on:*"]`).
- `map_svelte_component_attr_filter`: allowlist for Svelte component attrs; empty means allow all.
- `map_svelte_component_expr_policy`: `all` or `literal_only` for component attr expressions (default `literal_only`).
- `map_svelte_event_value_separator`: joiner between event name and handler (default ".").
- `map_svelte_html_show_event_value`: show handler value in event tokens (default true).
- `map_handler_qualifier`: `full`, `tail`, or `drop_prefix` for event handler values (default `full`).
