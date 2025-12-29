# repodex

Small CLI for indexing TypeScript/TSX or Go codebases and serving simple search/fetch operations.

## CLI

- `repodex init [--force]` - create `.repodex/` with default config and ignore (auto-detects profiles when possible).
- `repodex status [--json]` - show whether the index exists and if it is dirty.
- `repodex sync` - rebuild the on-disk index.
- `repodex q <query> [top_k] [dec|use] [w] [cc]` - run ranked keyword search with a short alias.
  - `dec` limits results to Go function declarations, `use` limits to Go call sites.
  - `w` matches whole identifiers only, `cc` matches case (default is case-insensitive substring).
  - Example: `repodex q Parse 15 dec w cc`
- `repodex files [glob] [--ext go,md] [--limit N]` - list indexed repo-relative paths with optional filtering.
- `repodex search --q "<query>" [--top_k N] [--score] [--no-format] [--json] [--color auto|always|never] [--no-color]` - run ranked keyword search (caps: top_k max 20).
- `repodex <line_or_range> <path> [--json]` - fetch file lines for a single range (plain `line:content` output by default).
- `repodex <path> [p:<k>|N|-N]` - read a known file path directly with preview, paging, head-only, or tail-only output.
- `repodex fetch --ids 1,2,... [--max_lines N]` - fetch chunk text for up to 5 ids (max_lines default/capped at 120).
- `repodex serve --stdio` - start the JSONL stdio protocol server.

## Profiles

Supported profiles: `ts_js`, `go`. `repodex init` auto-detects profiles based on repo contents when possible.
