# Task 006: Search-driven maintenance polish (time-gated lazy prune)

## Goal
Keep search-triggered hot/pop maintenance cheap in tight agent loops by time-gating lazy prune work.

## Scope
- `repodex q/search` maintenance hooks only.
- Add lightweight cadence metadata so prune runs only when needed.
- Keep self-healing behavior for new repos / stale stores.

## Constraints
- No user-facing flags.
- Minimal I/O and CPU overhead.
- Safe on missing/corrupt metadata (fallback to prune).

## Acceptance
- Repeated rapid `q/search` calls avoid redundant prune passes.
- Stores are still pruned eventually without explicit maintenance commands.
- Tests cover gated/no-op and prune-after-interval behavior.
