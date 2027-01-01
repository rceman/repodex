# RepoDex for AI Agents — minimal operational skill

RepoDex is a repo-navigation CLI that replaces `grep`/`cat`/`sed`/`find` for code reading. It indexes the repo once, then answers structure, search, and read queries in compact token-counted output. Use it as the default file tool in any repo.

## Setup — zero commands needed

Just run any command inside a git repo. On first use RepoDex auto-bootstraps: detects languages, writes `.repodex.json` + `.repodex/`, indexes. No `init`, no `sync`, no prompts. Works from any subdirectory.

## The five commands that cover 95% of work

| Need | Command | Output |
|---|---|---|
| Structure of repo or dir | `repodex map [path]` | one line per symbol with line ranges |
| Find implementation/usages | `repodex search "query" [path]` | grouped hits with line numbers |
| Read exact lines | `repodex 40-120 src/file.go` | numbered lines, capped at 150 |
| Read whole symbol | `repodex symbol src/file.go 42` | the enclosing func/type only |
| List files | `repodex files [glob]` | indexed vs other, grouped |

## Grammar that never bites

- **Query is exactly ONE argument.** Quote multi-word queries: `repodex search "read guard cache"`. Unquoted extra words are path scopes — a nonexistent scope is a hard error telling you to quote.
- **Path scopes must exist.** `repodex search flux internal` searches `flux` inside `internal/`. `.` means current directory.
- **One command per invocation.** Never chain with `&&`/`;`. Never `cd` first — run from where you are.
- **Reads are capped at 150 lines.** Larger ranges return the first 150 plus a continuation; request the next range explicitly. `--json` output stays pure JSON (notices go to stderr).

## Token-efficient workflow

1. `repodex map <dir>` — see structure without reading files (cheapest orientation).
2. `repodex search "term"` — locate; hits carry exact line numbers.
3. `repodex symbol <path> <line>` — read one function, not the file.
4. `repodex <start-end> <path>` — read minimal ranges only.
5. After editing a file, previously read ranges of that file are stale — re-read before editing again.

## What NOT to do

- Do not use `rg`/`grep`/`cat`/`sed`/`find` for code navigation — RepoDex output is strictly more compact.
- Do not re-read the same content in one task; the index and your context already have it.
- Do not read full files when a range or symbol suffices.
- Do not parse stdout of non-JSON modes with JSON parsers; pass `--json` for machine consumption.

## Trust properties (verified)

- Index is content-validated on every sync: edits by you, other agents, or `git restore` converge after the next `sync` or auto-healed command. Caveat: validation happens at sync time, not continuously — between your edit and the next sync, a `search`/`map` reflects the last synced generation. Concurrent writers to the same `.repodex` directory are not locked; serialized artifacts are written atomically per-file and a corrupt or incomplete generation is detected on load and rebuilt, but simultaneous `sync` invocations in one worktree are outside the tested contract.
- Unicode/Cyrillic/space-containing paths work everywhere (NUL-delimited git parsing).
- Output is never suppressed: every invocation returns full content, always safe in multi-agent worktrees.
- Windows/Linux/macOS portable single binary, no runtime dependencies.

## Cost reference (repodex repo itself, 176 files)

- Cold index: ~1.7 s. Incremental (1 file): ~0.7 s. Noop check: ~0.2 s.
- `map` output: one line per symbol — typically 5-20x cheaper than reading the same files.
