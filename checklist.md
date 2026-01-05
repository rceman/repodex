# checklist.md

- [x] Docs: remove all mentions of deleted `repodex q` features from README.md and repodex.md (topk, occ, json output, color, no-format, show-score, explain, scope output, and old header formats). Ensure examples match the new canonical output contract.
- [x] Docs: remove any `q` examples that show scope/range output like `164-208@168:`. `q` must show only `<line>: <text>`.

- [x] Output surface: remove scope/range hit formatting for `q` (no `start-end@line:` anywhere).
- [x] Output surface: remove `occ` logic and any `occ=` output.
- [x] Output surface: remove JSON output for `q` and all ANSI/color/no-format/show-score/explain/scope branches for `q`.
- [x] Output surface: ensure `q` uses exactly one canonical writer with 2 lines per hit: `-<path>` then `<line>: <text>`.

- [x] CLI: remove all `topk` support for `q` (no trailing int parsing, no `topk=` output).
- [x] CLI guard: `repodex q "x" 10` must error clearly and must not treat `10` as query text.
- [x] CLI: removed formatting flags must not appear in `repodex q -h` and must not be accepted by `q`.

- [x] Config/ignore: keep `.repodex.ignore` applied to scanning.
- [x] Config: simplify to only `Profiles[]`; error if empty; dominant profile is `Profiles[0]`.

- [ ] Hybrid: implement grepScanSet vs idxScanSet semantics and `ext:` filtering for both streams.
- [ ] Hybrid: implement grep-wins dedup by `(path,line)` before totals/ranking/paging.

- [ ] Determinism: enforce ordering only by path asc, line asc, text asc. Do not rely on OS walk/native scan order.
- [ ] Ranking: implement 3 ranks with precedence: Tests (Rank 2) overrides idxScanSet. Then Rank 1 (idxScanSet), then Rank 3 (other).
- [ ] MatchRank: High exact phrase, Mid ordered non-contiguous, Low otherwise including reversed.
- [ ] Mixing: apply 3-2-1 mixing within each Rank tier with the exact fill rule. Do not globally sort after mixing.

- [ ] Paging: implement paging with hits_per_group=6, page_cap=12, borrow/backfill, consumption-based, no repeats.
- [ ] Headers: reflect consumption using the explicit formula for start/end.
- [ ] Headers: canonical headers `>hits=N [next=p:k]`, `>idx a-b/total`, `>grep a-b/total`, `>grep 0/total` when page empty, `>grep 0/0` when total=0.

- [ ] Tests: add fixture-based tests for `p:1..p:3` using the embedded dataset and expected outputs (byte-for-byte).
- [x] Tests: remove or rewrite old `q` output tests asserting legacy formatting/headers.
- [ ] Validation: run `make test`, `make install`, and manual `go run ./cmd/repodex q "git failed" p:1..p:3`.
