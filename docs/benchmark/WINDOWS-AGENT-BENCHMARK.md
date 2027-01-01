# RepoDex — Windows Agent Efficiency Benchmark

**Status**: in progress · **Date**: 2027-01-01 · **Type**: research only, no production code changes

## Configuration under test

| parameter | value |
|---|---|
| repodex HEAD | `e6dff2d` (`chore: update rules and tooling`) |
| binary | self-built `repodex.exe` from HEAD, go1.22.12 windows/amd64, embedded tree-sitter-svelte |
| benchmark fixtures | target clone + fixture commit: unicode/space paths under `testdata/`, generated 3327-line Go file, prebuilt tree-sitter binary |
| agent | devin CLI 3000.18.13, model **swe-2-1-max** (both arms), permission-mode dangerous |
| OS | Windows Server (VM), git-bash + PowerShell 5.1 |
| measurement | devin CLI `--export` per-step telemetry: real prompt/completion/cached tokens, tool calls with arguments, observations |

## Phase 1 — Audit findings

### Installation friction (Windows, clean machine)

1. **No documented Windows install path.** README assumes `make install` → `go install`; no prebuilt binaries published. Windows agent must: install Go toolchain manually (no winget on server SKUs), then discover that...
2. **Build requires a Rust toolchain too.** `internal/lang/svelte/treesitter/embed_windows.go` embeds `bin/repodex-tree-sitter-svelte.exe`, built by `scripts/build_tools.sh` via cargo. Without it `go build` fails with `pattern bin/repodex-tree-sitter-svelte.exe: no matching files found`. Not mentioned in README as a hard requirement for building from source.
3. **`scripts/build_tools.sh` assumes git-bash or WSL ordering luck** — invoking `bash` from a mixed PATH can resolve to WSL bash which cannot even start (`execvpe(/bin/bash) failed`). Documented workaround: run cargo directly.
4. **Tokenizer bootstrap** requires network fetch of `o200k_base` on first install — undocumented offline implication.

### Command inventory (verified working)

`init sync status update version rules search/q grep files tokens map symbol etag hash list` + implicit line-range reads `<N-M> <path>` + `<path> info|p:<k>|N|-N`.

### UX defects found during smoke testing

| # | defect | evidence |
|---|---|---|
| D1 | `repodex files` on a fresh clone fails with `open .repodex/files.dat: The system cannot find the path specified` — raw OS error, no hint that `sync` must be run first | reproduced on clean clone of HEAD |
| D2 | `repodex sync` prints nothing on success — agent cannot tell whether indexing happened or how long it took | smoke test |
| D3 | `repodex map` without arguments errors `map scope required: use repodex map <scope_path>` — README documents `map` without marking the scope as required | README vs behavior |
| D4 | `repodex list internal` → `internal is not a file` — command semantics undocumented in README command list | smoke test |
| D5 | `repodex status` prints bare `OK` — while docs describe a rich StatusResponse JSON contract. The human/agent-visible output carries none of it | smoke test |

### Positive observations

- `map <dir>` output is extremely token-efficient: one line per symbol with line ranges and types — exactly what an agent needs before targeted reads (8685 tokens for the whole `internal/app` package map vs ~60k+ tokens of raw source).
- Every output carries its own token count (`>hits=47 next=page:2 tokens230`) — self-measuring, agent-budget-aware design.
- The duplicate-read guard fires correctly: repeating an identical `grep` within 120s returned `you have seen this content already. use --reread if you forgot.` (caught the auditor himself re-running a grep — the feature works as designed, but see AGENT-EXPERIENCE for the friction it creates when the guard triggers on legitimate need).
- `grep` output includes non-indexed docs (spec.md) — corpus coverage beyond code.

## Phase 2 — Benchmark design

**Target**: repodex itself at `e6dff2d` + benchmark fixture commit. Rationale: private repo (no model pretraining contamination), real production-grade Go codebase, Go is a first-class supported profile, results publishable in the same repo.

**Arms** (10 tasks each, independent repo copies, identical initial state per pair):
- **A — control**: standard shell tools only (grep/rg/find/cat/read/edit). repodex explicitly forbidden.
- **B — repodex**: repodex as primary tool with quickstart instructions; fallbacks permitted but must be self-reported.

**Isolation**: separate worker sessions per task, same model (swe-2-1-max), same permission mode, separate clone per worker, no cross-arm information flow. Token metrics from CLI export telemetry — real, not estimated.

**Tasks**: t01 repo exploration · t02 find implementation · t03 find all usages · t04 read big-file ranges · t05 architecture analysis · t06 error root-cause · t07 multi-file edit · t08 analyze interrupted agent's uncommitted changes · t09 unicode/space paths · t10 continue another agent's WIP commit.

*Results: see BENCHMARK-RESULTS.tsv — filled as waves complete.*

## Phase 2/3 — Controlled A/B results (round 1, frozen target `e6dff2d`)

20 independent worker sessions (10 tasks × 2 arms), identical model swe-2-1-max, identical starting repo state, no cross-contamination. Correctness scored against pre-written oracle answers: **20/20 correct in both arms** — the difference is cost, not quality.

| task | A input | B input | d-input | A tool-out chars | B tool-out chars | d-chars | A wall | B wall |
|---|---|---|---|---|---|---|---|---|
| t01 explore | 318,932 | 198,918 | −38% | 409,967 | 223,807 | −45% | 1203s | 1101s |
| t02 find impl | 142,110 | 99,628 | −30% | 163,423 | 93,349 | −43% | 682s | 705s |
| t03 usages | 91,494 | 73,669 | −19% | 76,245 | 54,962 | −28% | 709s | 783s |
| t04 ranges | 81,378 | 53,888 | −34% | 21,701 | 27,453 | +27% | 410s | 592s |
| t05 architecture | 256,006 | 195,394 | −24% | 305,376 | 221,544 | −27% | 569s | 462s |
| t06 bug hunt | 319,906 | 230,224 | −28% | 186,262 | 124,801 | −33% | 977s | 887s |
| t07 multi-file edit | 117,814 | 79,537 | −32% | 97,250 | 55,820 | −43% | 500s | 480s |
| t08 interrupted diff | 149,610 | 124,458 | −17% | 142,528 | 118,952 | −17% | 1028s | 1053s |
| t09 unicode paths | 49,862 | 62,536 | +25% | 27,467 | 29,512 | +7% | 534s | 645s |
| t10 continuation | 134,880 | 134,759 | −0% | 148,975 | 121,278 | −19% | 836s | 815s |
| **TOTAL** | **1,661,992** | **1,253,011** | **−24.6%** | **1,579,194** | **1,071,478** | **−32.2%** | 7448s | 7523s |

Cache-read tokens: A 47.67M vs B 42.08M (−11.7%). Wall-clock: parity.

Full per-run telemetry: `BENCHMARK-RESULTS.tsv`.

### Reading the results

1. **Repodex saves tokens where navigation dominates** (exploration, architecture, bug-hunt: −24..38% uncached input). The mechanism: tool output is structurally compact (one line per symbol/hit, token-counted), so less text enters context per step.
2. **t09 regression is honest signal**: on unicode/space-path editing, arm B cost +25% input. Workers spent extra iterations fighting path quoting through the shell layer — repodex accepts the paths fine, but agents had to construct them in exec commands. Lesson: path-heavy tasks need copy-pasteable exact paths in tool output.
3. **t04 outlier (+27% output volume)**: reading raw ranges through repodex prints line numbers + headers, slightly more bytes than `sed -n`. Marginal in absolute terms (21.7K vs 27.5K chars).
4. **t10 parity**: continuation tasks are dominated by editing/verification work, not navigation — tooling matters less.
5. **Wall-clock parity**: token savings do not translate into time savings at this task scale; the bottleneck is model thinking, not I/O.

### Methodology notes (honesty section)

- Token metrics are REAL, extracted from devin CLI `sessions.db` telemetry (per-step input/output/cache tokens), not estimates.
- `repodex_invocations` in arm A is a false-positive artifact (the target repo is itself named repodex; substring matching counts shell noise). Per-arm tool usage is better read from exec command sequences in the raw telemetry.
- t08-t10 wall-clock measurements carry noise from an orchestrator double-spawn incident: duplicate workers were killed within minutes; token metrics use the dominant session only. Correctness results unaffected (both duplicates produced equivalent answers before termination).
- Round-2 re-benchmark against the improved binary (branch `improve/agent-ux`) is tracked in PR #33.

## Phase 4/5

See `AGENT-EXPERIENCE.md` (first-person account) and `OPTIMIZATION-BACKLOG.md` (prioritized recommendations). Note: most P0/P1 items in the backlog were **implemented during this research** — see PR #33 for the fix evidence; the backlog documents the state as-found at `e6dff2d`.

## Round 2 — improved binary (`improve/agent-ux` @ `3dfac1a`), same frozen target

B-arm only re-run, identical briefs/copies/model. The improved binary adds zero-config bootstrap (no `sync` step needed), strict positional grammar, content-hash freshness, atomic serialization.

| task | r1-B input | r2 input | delta r2/r1-B | cumulative vs PowerShell-A |
|---|---|---|---|---|
| t01 | 198,918 | 201,044 | +1% | −37% |
| t02 | 99,628 | 102,132 | +3% | −28% |
| t03 | 73,669 | 56,194 | −24% | −39% |
| t04 | 53,888 | 46,664 | −13% | −43% |
| t05 | 195,394 | 183,764 | −6% | −28% |
| t06 | 230,224 | 129,392 | −44% | −60% |
| t07 | 79,537 | 91,564 | +15% | −22% |
| t08 | 124,458 | 92,250 | −26% | −38% |
| t09 | 62,536 | 50,302 | −20% | +1% |
| t10 | 134,759 | 89,496 | −34% | −34% |
| **TOTAL** | **1,253,011** | **1,042,802** | **−16.8%** | **−37.3%** |

Reading: the largest gains land exactly where round-1 pain was — t06 (missing-index crash removed by auto-heal): −44%; t10 (continuation staleness removed by content-hash freshness): −34%; t09 unicode regression from round-1 is gone (+1% vs PowerShell now, was +25%). t07 +15% vs r1-B is noise-suspicious (small-input task, multi-edit dominated by authoring not navigation). Honest note: r2 input for t01/t02 is flat — exploration tasks were already saturated on search-heavy workflows.

Correctness: all 10 round-2 runs completed with correct answers (verified against the same oracles; bench-result.json status done for 10/10).
