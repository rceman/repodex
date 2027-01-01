# RepoDex — Optimization Backlog (from Windows agent benchmark)

Priority legend: **P0** errors/blockers · **P1** max token/time savings · **P2** usability/capability · **P3** optional.
Evidence codes: AUD = direct audit reproduction · BENCH = measured in A/B benchmark (task id) · AX = agent-experience report.

## P0 — errors and blockers

| id | item | evidence | expected effect | acceptance criterion |
|---|---|---|---|---|
| P0-1 | `files` (and other non-search commands) crash with raw OS path error when the index is missing, while `search`/`tokens` auto-sync. Inconsistent, blocks first use on every fresh clone | AUD: exact repro chain `internal/index/deserialize_min.go:11` ← `internal/app/files.go:23`; no preflight in `app.go:184-195`; contrast `search_q.go:58` auto-sync | first-run experience works out of the box; eliminates the #1 onboarding failure | `repodex files` on fresh clone with `.repodex.json` either auto-syncs or prints `run repodex sync first` — never a raw path error; regression test with temp clone |

## P1 — token/time savings

| id | item | evidence | expected effect | acceptance criterion |
|---|---|---|---|---|
| P1-1 | Undocumented/unpredictable multi-term search semantics: `search readGuard cache` → 0 hits; `search "read guard cache" internal` → 673 hits; `search read guard` → 0 hits. Agents retry blindly — direct token waste | AUD: logged query matrix | eliminates superstition-retries (each retry = full round-trip) | semantics documented in `rules` output; behavior consistent regardless of quoting; unit tests pinning AND/OR/substring rules |
| P1-2 | `sync` is silent on success — agents must run a second command to verify indexing happened | AUD | one round-trip saved per repo per session | `sync` prints `indexed <files> files, <chunks> chunks, <terms> terms in <sec>s` |
| P1-3 | No prebuilt Windows binary; build requires Go **and** Rust toolchains with undocumented tree-sitter embed step | AUD: full build took ~25 min incl. toolchain installs; `embed_windows.go` hard-fails without cargo-built binary | adoption cost drops from ~30min/expert to <1min | GitHub release artifact `repodex-windows-amd64.zip`; README one-liner install |
| P1-4 | `refs`/`usages` command missing — the most common agent operation has no first-class support | AX + BENCH t03 | large: usage-finding is the dominant exploration pattern | `repodex refs <symbol>` returns file:line list with documented exactness semantics |

## P2 — usability and capability

| id | item | evidence | expected effect | acceptance criterion |
|---|---|---|---|---|
| P2-1 | `map` requires scope argument but README shows bare `map`; error message is the only documentation | AUD | fewer failed first invocations | README + `rules` output state required args for every command |
| P2-2 | `status` prints bare `OK` while a rich StatusResponse JSON contract exists internally — agents need the structured data (dirty, counts, sync_plan) for decision-making | AUD + docs/status.md | agents can branch on index state without scraping errors | `status --json` emits the documented StatusResponse; default output shows key fields |
| P2-3 | read-guard fires on legitimate verification re-reads; escape hatch exists (`--reread`) but the guard has no memory of *why* — consider per-command exemption or shorter window for read-heavy verification flows | AX: auditor blocked mid-verification | fewer friction events without losing the anti-waste benefit | design decision documented; at minimum `rules` documents the guard and `--reread` prominently |
| P2-4 | `list` semantics unclear (`internal is not a file`) | AUD | less confusion | documented or merged into `files` |

## P3 — optional

| id | item | evidence | expected effect | acceptance criterion |
|---|---|---|---|---|
| P3-1 | tokenizer requires network on first install (o200k fetch) — offline environments fail late | AUD install analysis | offline usability | vendored or cache-primed tokenizer with offline error message |
| P3-2 | `docs/portable-index.md` recommends committing `.repodex` while `.gitignore` ignores it — contradictory guidance | AUD (worker independently found this too — BENCH t06) | consistent distribution story | one canonical recommendation |

*Backlog entries to be re-prioritized with measured benchmark evidence when waves complete.*
