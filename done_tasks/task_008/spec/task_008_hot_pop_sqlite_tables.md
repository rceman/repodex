# Task 008: Migrate hot/pop storage to structured SQLite tables

## Goal
Replace KV JSON blob storage for hot/pop with structured SQLite tables for cheaper updates, pruning, and top-N reads.

## Scope
- Storage/schema migration for popularity and hot data.
- Keep command behavior/output unchanged (`pop`, `hot`, `q/search`).
- Backward-compatible read/migrate from existing blob format.

## Constraints
- Performance-first (agent loop latency + low I/O).
- No extra CLI complexity.
- Safe migration and fallback behavior.

## Acceptance
- Commands continue working with existing repos containing old blob data.
- Hot/pop reads/writes/prune operations use table-based storage after migration.
- Tests cover migration and normal operation.
