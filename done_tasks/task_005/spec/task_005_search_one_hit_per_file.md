# Task 005: Search early-page breadth (one hit per file first)

## Goal
Improve `repodex q/search` token efficiency for agents by preferring breadth on early pages when many files match.

## Scope
- Change page composition / ordering behavior for `q/search` display only.
- Prefer at most one hit per file on early pages before showing additional hits from the same file.
- Preserve existing match filtering, bucket quality, grep/idx quotas, and hot/pop tie-break semantics.

## Constraints
- Agent-first and token-efficiency-first.
- No new CLI flags/params for v1.
- Deterministic output.

## Acceptance
- Early pages show more unique files when there are many multi-hit files.
- Later pages still expose additional hits from same files.
- Existing relevance structure remains intact (bucket-local changes only unless page composition requires spillover).
- Tests cover mixed multi-hit/single-hit scenarios for both idx and grep streams.
