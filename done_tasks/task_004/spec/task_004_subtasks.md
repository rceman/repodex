1. [ ] Define exact lazy-prune trigger cadence in `runSearch` (every call vs time-gated).
2. [ ] Decide search-based hot update policy (top result only / top N / file dedup per query).
3. [ ] Ensure search-based hot updates remain low-weight and bucket-safe.
4. [ ] Benchmark impact on `repodex q/search` latency (perf-first).
