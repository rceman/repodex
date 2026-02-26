1. [ ] Tighten search output token budget by default (agent-first)
   - Reduce snippet bytes adaptively when result count is high.
   - Trim low-value prefixes more aggressively in displayed snippets.
   - Prefer one hit per file on early pages when many files match (high-value idea for agent scanning efficiency).

2. [ ] Keep ranking transparency token-cheap
   - Add compact ranking hints only when needed (for agents), without verbose explain modes or extra flags.
   - Preserve deterministic ordering and stable output shape.

3. [ ] Add zero-command maintenance defaults
   - Auto-run fast no-op popularity sync in `repodex hot` (like search already does).
   - Auto-prune hot/pop stores lazily during normal commands.
   - Prefer `repodex search` / `repodex q` as the primary prune trigger (highest call frequency; effectively cron-like in agent workflows).
   - Consider updating `hot` from `repodex search` / `repodex q` usage too (likely low-weight and/or top-result-only) so repeated agent search flows reinforce active files without requiring explicit reads every time.

4. [ ] Move hot/pop persistence from JSON blobs-in-KV to structured SQLite tables
   - Cheaper incremental updates and top-N reads.
   - Better long-term maintainability and less write amplification.

5. [ ] Improve search result dedup/compression for token efficiency
   - Collapse near-duplicate displayed hits from the same file.
   - Prefer the highest-value snippet per file/cluster on earlier pages.

6. [ ] Improve preview-mode token efficiency (display-only)
   - Smarter clipping around likely-interest regions in path preview mode.
   - Keep exact range/path reads unchanged.

7. [ ] Continue tuning agent-optimized defaults (not flags)
   - Strengthen defaults for `q/search` so agents rarely need extra params.
   - Favor stable, compact, grep-first, low-noise output.

8. [ ] Improve popularity quality without CLI complexity
   - Recency-weighted git popularity scoring.
   - Churn dampening / file-type weighting where useful.

9. [ ] Expand output normalization for token efficiency
   - Additional display-only compaction for repetitive punctuation/noise.
   - Keep code semantics and match visibility intact.

10. [ ] Improve agent retry/error guidance
   - More corrective error messages with exact next valid command shapes.
   - Reduce repeated invalid retries and wasted turns.

11. [ ] Improve pagination efficiency for agent workflows
   - Smarter page composition when many results are same-file or low-value.
   - Bound output tokens more directly by display strategy, not only result count.

12. [ ] Add repodex perf benchmarks for agent loops
   - Benchmark `q/search`, `pop sync`, and `hot` in repeated agent usage patterns.
   - Optimize for latency + token output together.
