1. [ ] Decide exact tie-break precedence relative to existing `entryRank` and lexical sort.
2. [ ] Verify performance on large result sets (candidate-only score loads, no full-table scans).
3. [ ] Tune default `rank_score` weights (`hot` vs `pop`) after observing `repodex hot` output.
