1. [ ] Improve git popularity scoring quality without adding CLI complexity:
   recency-weighted commits, churn dampening, and stable normalization.
2. [ ] Improve hot cooldown behavior per file/event to reduce noisy boosts from repeated agent loops.
3. [ ] Add lazy hot/pop maintenance via `repodex search` / `repodex q` usage (high-frequency trigger):
   auto-prune stores and lightweight upkeep as part of normal search flow.
4. [ ] Consider low-weight `hot` updates from search usage (agent-first), with safeguards against self-reinforcing noise:
   likely top-result-only and/or capped per query invocation.
5. [ ] Keep CLI surface minimal (no new flags by default); prefer stronger agent-optimized defaults.
6. [ ] Add tests for maintenance hooks, cooldown tuning changes, and any search-based hot update policy.
7. [ ] Run `make test`.
8. [ ] Run `make install`.
