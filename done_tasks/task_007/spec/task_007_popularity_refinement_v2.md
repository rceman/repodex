# Task 007: Popularity scoring refinement v2

## Goal
Improve git-based popularity quality without increasing CLI complexity.

## Focus areas
- Better handling of rename-heavy history.
- Stronger dampening for mass-format / churn commits.
- Optional path-based dampening for known noisy/generated areas.

## Constraints
- Keep `repodex popularity` and search integration outputs deterministic.
- No new flags in v1 refinement.
- Preserve incremental/full sync behavior.

## Acceptance
- Popularity scores remain stable and reproducible.
- Noisy mass-touch commits have reduced distortion.
- Tests cover rename/churn edge cases and parser behavior.
