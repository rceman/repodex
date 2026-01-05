## Subtask 2: Canonical q pipeline, paging, tests, and validation

Goal: implement the new hybrid search pipeline and lock it in with fixtures.

### Scope
- Hybrid pipeline: idx + grep streams, grep-wins dedup by `(path,line)`, deterministic ordering.
- Ranking and mixing: 3 ranks, MatchRank buckets, 3-2-1 mixing with exact fill rules, no global sort after mixing.
- Paging: `hits_per_group=6`, `page_cap=12`, borrow/backfill, consumption-based headers, and `next=p:k` only when more remains.
- Output contract: only `<line>: <text>` entries, `>hits` and `>idx`/`>grep` headers exactly as specified.
- Tests: fixture-based tests for `p:1..p:3` using embedded dataset and expected output blocks.
- Validation: run `make test`, `make install`, and manual `go run ./cmd/repodex q "git failed" p:1..p:3`.

### Deliverables
- Unified `Entry` model for idx and grep in the pipeline.
- Deterministic sorting by `path`, `line`, `text`.
- Correct 3-rank precedence: Tests override idxScanSet, then Rank 1, then Rank 3.
- Borrow/backfill with no repeated entries across pages.
- Exact header and entry formatting per task contract.
- Fixture tests that pass and replace legacy `q` output tests.

### Exit criteria
- `repodex q "git failed" p:1..p:3` matches the expected outputs byte-for-byte.
- No repeats across pages; grep-wins dedup enforced.
- Headers match the consumption formula and `>grep 0/10` is shown for empty grep pages.
- All tests pass and manual validation commands succeed.

