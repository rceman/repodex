# HANDOFF — RepoDex Windows Agent Benchmark (round 1)

**Date**: 2027-01-01 · **Branch**: `research/windows-agent-benchmark` · **Type**: research only

## Exact state

| item | value |
|---|---|
| audited repodex HEAD | `e6dff2d` (main, frozen) |
| fix branch | `improve/agent-ux` @ `96f489e` (PR #33, draft) |
| benchmark harness | `C:/bench/` on the research Windows VM (not committed — contains worker telemetry, fixtures, orchestration scripts) |
| agent model | swe-2-1-max, devin CLI 3000.18.13, permission-mode dangerous, both arms |
| OS | Windows Server, git-bash + PowerShell 5.1, no winget |

## Results summary (round 1, frozen `e6dff2d`)

- 20/20 runs correct in BOTH arms — the difference is cost, not quality.
- Uncached input tokens: **−24.6%** aggregate (1,661,992 → 1,253,011).
- Tool output volume: **−32.2%** aggregate (1,579,194 → 1,071,478 chars).
- Cache-read tokens: −11.7%. Wall-clock: parity.
- Honest regressions: t09 unicode-path task cost +25% input in arm B (shell quoting friction); t04 raw-range reads slightly more output bytes than sed.

## What round 2 measures

`improve/agent-ux` @ `96f489e` vs same frozen target: zero-config bootstrap (no `sync` needed), strict positional grammar with hard errors, content-hash index freshness (cross-process), duplicate-read suppression removal, capped-read JSON purity, portable single-binary distribution. In flight at time of writing.

## Reproduction

1. Harness layout: `C:/bench/{repodex,target-src,repodex-dev,reposuite-repodex,runs,runs2,tasks,briefs,briefs2,results,bin,dist}`.
2. Worker copies frozen at `e6dff2d` + fixture commit (unicode paths, generated 3327-line file, prebuilt tree-sitter binary, planted defects for t08/t10).
3. Spawn: `python ~/.devin-helper/devin-helper spawn worker <brief> --model swe-2-1-max --name <n> --cwd <repo-copy>`.
4. Telemetry extraction: `python C:/bench/analyze_db.py` (reads devin CLI sessions.db — real per-step token metrics), correctness scoring: `oracles.md` → `scores.json`, TSV compile: `compile_tsv.py`.
5. Verification gates for the fix branch: `verify_p1.py`, `verify_gates.py`, `measure_index.py` — all green at `96f489e`.

## Known limitations

- t08–t10 wall-clock carries noise from an orchestrator double-spawn incident (duplicates killed within minutes; token metrics use dominant session).
- `repodex_invocations` counts in arm A are substring-match false positives (target repo is itself repodex).
- Harness is VM-local; the fixture-generation scripts are in `setup_runs.py` / `round2.py` / `fixtures2.py` — copying them into the repo was intentionally skipped (they are scaffolding, not product).

## Open threads

- Round-2 re-benchmark (B-arm, improved binary) — in flight.
- Consolidation audit vs `rceman/reposuite-repodex` (baseline `65c7a11`) — started per Chief Architect addendum 2027-01-01 20:30.
- New-feature work in old repodex: PAUSED per the same addendum; only correctness fixes already landed.
