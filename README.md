# repodex

Small CLI for indexing TypeScript/TSX or Go codebases and serving simple search/fetch operations.

## CLI

- `repodex init [--force]` - create `.repodex/` with default config and ignore (auto-detects profiles when possible).
- `repodex status [--json]` - show whether the index exists and if it is dirty.
- `repodex sync` - rebuild the on-disk index.
- `repodex q <query...> [dec|use] [w] [cc] [ext:<spec>] [p:<k>]` - run ranked keyword search with a short alias.
  - `dec` limits results to Go function declarations, `use` limits to Go call sites.
  - `w` matches whole identifiers only, `cc` matches case (default is case-insensitive substring).
  - Example: `repodex q Parse dec w cc ext:go`
- `repodex files [glob] [ext:go,md]` - list indexed repo-relative paths with optional filtering.
- `repodex <line_or_range> <path> [--json]` - fetch file lines for a single range (plain output prepends `>etag=<hex> lines=<total>`).
- `repodex <path> [info|info:N|p:<k>|N|-N]` - read a known file path directly with header-only info, preview, paging, head-only, or tail-only output (default header shows `out=` ranges and optional `next=p:<k>`; `info` outputs `<lines> <hash> <pages>` and `info:N` prints the same header followed by structure lines per level).
- `repodex etag <path> <line_or_range>` - print a short ETag for the resolved range (single line, 16-hex).
- `repodex hash <path>` - print a stable hash for a file (single line, hex).
- `repodex structure <path>` - print a compact structure view for a Go file (types, funcs, methods) with line ranges.

## Profiles

Supported profiles: `ts_js`, `go`. `repodex init` auto-detects profiles based on repo contents when possible.

## Config

`.repodex.json` supports optional overrides:
- `preview_allow`: list of file or directory paths to allow for preview/index/search/map/structure/files even if ignored.
- `default_path_info_level`: default `info:N` level (0-3) for `repodex <path> info`.
