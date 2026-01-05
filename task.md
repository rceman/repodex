````markdown
# Codex Task

## Task ID
task 153900_020126

## Pre-task prompt
Refactor `repodex q` to a single canonical plain text output with hardcoded paging (`hits_per_group=6`, `page_cap=12`). Remove all legacy output variants (JSON, colors, formatting flags, `occ`, and any scope or range prefix like `start-end@line:`). Remove all `topk` support for `q` (including trailing int). Implement hybrid paging as two streams (idx and grep) with grep-wins dedup, deterministic ranking and 3-tier mixing, plus borrow/backfill so pages never repeat entries. Simplify config to only `Profiles[]` while keeping `.repodex.ignore`. Replace legacy `q` output tests with fixture-based tests asserting exact output for `p:1..p:3` using the embedded dataset and expected outputs.

## Task title
Refactor `repodex q`: canonical output, remove `topk` and scope formatting, stable hybrid paging, fixture tests

## Context and scope
`repodex q` hybrid mode currently has unstable paging and too many legacy output surfaces (`topk`, `occ`, scope or range output, formatting flags, color, JSON, debug output). We need a minimal, stable output contract optimized for agents: deterministic ordering, stable paging with borrow/backfill, and no repeats across pages. Config must expose only `Profiles[]`. Ignore rules remain in `.repodex.ignore`.

### In scope
- `repodex q` hybrid behavior: idx + grep, dedup, ranking, mixing, stable paging, headers.
- Output refactor: remove scope or range output, remove `occ`, remove color, remove JSON, remove all formatting flags. One canonical output only.
- CLI cleanup: remove all `topk` support for `q` (no trailing int, no `topk=` output).
- Config cleanup: user config supports only `Profiles[]`. `.repodex.ignore` remains active.
- Replace legacy `q` output tests with fixture-based tests for pages `p:1..p:3` (byte-for-byte).

### Out of scope
- IDE warnings.
- Refactors of non-`q` commands.
- Advanced file priority rules beyond the simplified Rank model in this task.

## Canonical output contract for `repodex q`

### Hardcoded paging constants
- `hits_per_group = 6` (target per stream per page)
- `page_cap = 12` (max total per page across idx + grep after borrow)
Not user-configurable and not printed.

### Output contract: no scope or chunk ranges
For `repodex q`, any scope or range formatting is forbidden:
- Do not print `start-end@line:` patterns anywhere (example: `164-208@168:`).
- Print only `<line>: <text>` for both idx and grep hits.
- `q` must have exactly one canonical output format.

### Main header
- Always print: `>hits=<N>`
- Append ` next=p:<k>` only if, after assembling the current page (after borrow/backfill), there are remaining entries in either stream.
`N` is total hits after grep-wins dedup and before paging.

### Section headers
For each enabled section:
- If `total == 0`: `>idx 0/0` or `>grep 0/0`
- Else if `shown == 0`: `>idx 0/<total>` or `>grep 0/<total>`
- Else: `>idx <start>-<end>/<total>` or `>grep <start>-<end>/<total>`

#### Consumption formula (hard gate)
Let `idxConsumedBefore` be the number of idx entries already consumed by pages `< p:k`.
Then on page `p:k`:
- `idxStart = idxConsumedBefore + 1` (if idx shows >0 entries)
- `idxEnd = idxConsumedBefore + idxShownThisPage`

Same for grep (`grepConsumedBefore`, `grepStart`, `grepEnd`).
Borrow increases `idxShownThisPage` or `grepShownThisPage`. Headers must reflect that.

### Entry format (hard gate)
Each hit is exactly 2 lines:
1) `-<path>`
2) `<line>: <text>`

No colors, no JSON, no extra fields, no scope or range prefixes.

## Hybrid model: scan sets, ext: semantics, and dedup

### Scan sets
- `grepScanSet`: repository files minus `.repodex.ignore` exclusions.
- `idxScanSet`: subset of `grepScanSet` indexable by the dominant profile.
- Dominant profile is `Profiles[0]`.
- `ext:<spec>` filters both streams.
- If idx has no eligible files for that ext, idx total becomes 0.
- Grep may still return results if eligible files exist in `grepScanSet`.

### Dedup policy (grep wins)
In hybrid mode:
1) Compute grep results first.
2) Remove from idx any entry with the same `(path, line)` as a grep entry.
3) Grep entries remain unchanged.

Dedup happens before totals, ranking, mixing, ordering, paging.

## Determinism requirement (hard gate)
All ordering must be deterministic and independent of OS directory walk order. Do not rely on native scan order.

Stable ordering keys, in order:
1) `path` asc (lexicographic)
2) `line` asc (numeric)
3) `text` asc (final tie-breaker)

## Ranking and mixing (simplified)

### Rank model (hard gate)
Use exactly 3 ranks:
- **Rank 1:** files in `idxScanSet`
- **Rank 2:** tests (Go: suffix `_test.go`)
- **Rank 3:** all other files (configs, docs, readmes, licenses, everything else)

Precedence rule (hard gate):
- If a file matches **Tests**, it is **Rank 2** even if it is in `idxScanSet`.
- Otherwise apply Rank 1, then Rank 3.

Note: In real execution, idx stream will only contain Rank 1 or Rank 2 entries because idx hits come from idxScanSet. Rank 3 is mainly relevant for grep.

### MatchRank
Case-insensitive, based on entry text:
- **High:** exact contiguous phrase `git failed`
- **Mid:** contains both tokens in correct order but not contiguous (`git ... failed`)
- **Low:** otherwise, including reversed order like `failed git` or single-token hits

### Mixing per stream
Build the final ordered list per stream as:
1) Partition entries by Rank in order: Rank 1, then Rank 2, then Rank 3.
2) For each Rank tier:
   - Bucket by MatchRank: High, Mid, Low.
   - Sort within each bucket by the deterministic ordering keys (`path`, `line`, `text`).
   - Emit blocks of 6 entries using 3-2-1: 3 High, 2 Mid, 1 Low.
   - Fill rule (exact):
     - Fill missing High slots from Mid, then Low.
     - Fill missing Mid slots from Low.
     - Fill missing Low slots from remaining Mid, then High.
3) Do not globally sort after mixing (hard gate). Only sort inside buckets before mixing.

## Paging with borrow/backfill
- Target per page: idx up to 6, grep up to 6.
- Cap total entries per page at 12.
- If one stream has fewer than 6 remaining entries for that page, the other stream borrows unused slots up to the cap.
- Paging is consumption-based: `p:2` must never repeat entries from `p:1` regardless of borrow.
- Borrow affects counts per page, not global ordered lists.
- Section header `a-b/total` must reflect actual consumption using the consumption formula.

## CLI cleanup requirements

### Remove topk support for q
- No trailing int argument for `q`.
- Remove any parsing, help text, or output that mentions `topk`.
- `repodex q "x" 10` must be rejected with a clear error and must not treat `10` as query text.

### Remove formatting and scope flags for q
Delete flags and code paths for:
- `color`
- JSON output for `q`
- `no-format`
- `show-score`
- `explain`
- `scope`
- `occ`

No compatibility shims.

#### Help/interface requirement (hard gate)
These flags must not be accepted by `q` and must not appear in `repodex q -h`.
If the CLI framework defines flags globally, refactor so `q` does not register or accept them. Do not leave them as ignored or no-op for `q`.

## Config cleanup
- User config supports only: `Profiles []string`
- Dominant profile is `Profiles[0]`
- If empty, error with a clear message
- `.repodex.ignore` remains the ignore mechanism

## Tests: fixture dataset and expected pages (authoritative)

### Fixture notes
- Rank markers `[R1] [R2] [R3]` are embedded in fixture `Text` for visual verification only.
- Implementation must not rely on fixture input order. Ordering is defined by the ranking and mixing rules above.

### Fixture types and data (query: `git failed`)
~~~go
type Entry struct {
    Path string
    Line uint32
    Text string
}

// idxEntries includes duplicates that must be removed by grep-wins dedup on (path,line).
var idxEntries = []Entry{
    // Rank 1 (idxScanSet), High
    {Path: "internal/app/app.go", Line: 910, Text: `[R1] return fmt.Errorf("git failed")`}, // DUP#1 (removed by grep)
    {Path: "internal/app/git.go", Line: 44, Text: `[R1] const gitFailMsg = "git failed"`},
    {Path: "internal/format/search.go", Line: 262, Text: `[R1] // "git failed" should be printed as a single entry`},
    {Path: "internal/search/search.go", Line: 312, Text: `[R1] // git failed: fallback to literal scan`},

    // Rank 1, Mid
    {Path: "cmd/repodex/main.go", Line: 77, Text: `[R1] case "git": // failed is handled elsewhere`},
    {Path: "internal/app/app.go", Line: 912, Text: `[R1] log.Printf("git operation failed: %v", err)`},

    // Rank 1, Low
    {Path: "internal/app/app.go", Line: 940, Text: `[R1] if strings.Contains(msg, "failed") && strings.Contains(msg, "git") {}`},
    {Path: "internal/app/git.go", Line: 61, Text: `[R1] if gitCmdFailed { return errors.New("failed git cmd") }`},
    {Path: "internal/search/index.go", Line: 128, Text: `[R1] if err != nil { return fmt.Errorf("index failed") }`},
    {Path: "internal/search/search.go", Line: 550, Text: `[R1] GitBaseHead string ` + "`json:\"git_base_head,omitempty\"`" + ``},
    {Path: "internal/zzz/misc.go", Line: 10, Text: `[R1] var gitX = "git"`},
    {Path: "internal/zzz/misc.go", Line: 11, Text: `[R1] return errors.New("failed")`},
    {Path: "internal/zzz/misc.go", Line: 20, Text: `[R1] // git`},

    // Rank 2 (tests), duplicates
    {Path: "internal/app/search_q_test.go", Line: 171, Text: `[R2] return fmt.Errorf("git failed")`}, // DUP#2 (removed by grep)
    {Path: "internal/search/search_test.go", Line: 122, Text: `[R2] return fmt.Errorf("git failed")`}, // DUP#3 (removed by grep)

    // Rank 2, High
    {Path: "internal/app/search_q_test.go", Line: 193, Text: `[R2] if !strings.Contains(out, "git failed") { t.Fatal("git failed") }`},
    {Path: "internal/search/search_test.go", Line: 140, Text: `[R2] t.Run("git failed case", func(t *testing.T) {})`},
    {Path: "internal/search/search_test.go", Line: 188, Text: `[R2] require.Contains(t, got, "git failed")`},

    // Rank 2, Mid
    {Path: "internal/app/search_q_test.go", Line: 218, Text: `[R2] "git operation failed",`},

    // Rank 2, Low
    {Path: "internal/search/search_test.go", Line: 201, Text: `[R2] require.Contains(t, got, "failed git")`},
    {Path: "internal/zzz/misc_test.go", Line: 5, Text: `[R2] t.Log("git")`},
    {Path: "internal/zzz/misc_test.go", Line: 6, Text: `[R2] t.Log("failed")`},
    {Path: "internal/zzz/misc_test.go", Line: 7, Text: `[R2] t.Log("git only")`},
}

var grepEntries = []Entry{
    // Rank 1 (idxScanSet), High
    {Path: "internal/app/app.go", Line: 910, Text: `[R1] return fmt.Errorf("git failed")`}, // DUP#1
    {Path: "internal/app/git.go", Line: 45, Text: `[R1] fmt.Println("git failed")`},
    {Path: "internal/format/search.go", Line: 263, Text: `[R1] // example: "git failed"`},
    {Path: "internal/search/search.go", Line: 313, Text: `[R1] // note: "git failed" literal mode`},

    // Rank 2 (tests), High
    {Path: "internal/app/search_q_test.go", Line: 171, Text: `[R2] return fmt.Errorf("git failed")`}, // DUP#2
    {Path: "internal/app/search_q_test.go", Line: 194, Text: `[R2] require.Contains(t, out, "git failed")`},
    {Path: "internal/search/search_test.go", Line: 122, Text: `[R2] return fmt.Errorf("git failed")`}, // DUP#3
    {Path: "internal/search/search_test.go", Line: 141, Text: `[R2] t.Run("git failed", func(t *testing.T) {})`},
    {Path: "internal/search/search_test.go", Line: 189, Text: `[R2] require.Equal(t, "git failed", got)`},

    // Rank 3 (other), High
    {Path: "README.md", Line: 19, Text: `[R3] Example: repodex q "git failed"`},
}
~~~

### Expected outputs (after grep-wins dedup)
After dedup:
- `idxTotal = 20` (23 minus 3 duplicates)
- `grepTotal = 10`
- `hits = 30`

#### Expected p:1
```text
>hits=30 next=p:2
>idx 1-6/20
-internal/app/git.go
44: [R1] const gitFailMsg = "git failed"
-internal/format/search.go
262: [R1] // "git failed" should be printed as a single entry
-internal/search/search.go
312: [R1] // git failed: fallback to literal scan
-cmd/repodex/main.go
77: [R1] case "git": // failed is handled elsewhere
-internal/app/app.go
912: [R1] log.Printf("git operation failed: %v", err)
-internal/app/app.go
940: [R1] if strings.Contains(msg, "failed") && strings.Contains(msg, "git") {}
>grep 1-6/10
-internal/app/app.go
910: [R1] return fmt.Errorf("git failed")
-internal/app/git.go
45: [R1] fmt.Println("git failed")
-internal/format/search.go
263: [R1] // example: "git failed"
-internal/search/search.go
313: [R1] // note: "git failed" literal mode
-internal/app/search_q_test.go
171: [R2] return fmt.Errorf("git failed")
-internal/app/search_q_test.go
194: [R2] require.Contains(t, out, "git failed")
````

#### Expected p:2 (borrow: grep has 4 remaining, idx borrows 2 and shows 8)

```text
>hits=30 next=p:3
>idx 7-14/20
-internal/app/git.go
61: [R1] if gitCmdFailed { return errors.New("failed git cmd") }
-internal/search/index.go
128: [R1] if err != nil { return fmt.Errorf("index failed") }
-internal/search/search.go
550: [R1] GitBaseHead string `json:"git_base_head,omitempty"`
-internal/zzz/misc.go
10: [R1] var gitX = "git"
-internal/zzz/misc.go
11: [R1] return errors.New("failed")
-internal/zzz/misc.go
20: [R1] // git
-internal/app/search_q_test.go
193: [R2] if !strings.Contains(out, "git failed") { t.Fatal("git failed") }
-internal/search/search_test.go
140: [R2] t.Run("git failed case", func(t *testing.T) {})
>grep 7-10/10
-internal/search/search_test.go
122: [R2] return fmt.Errorf("git failed")
-internal/search/search_test.go
141: [R2] t.Run("git failed", func(t *testing.T) {})
-internal/search/search_test.go
189: [R2] require.Equal(t, "git failed", got)
-README.md
19: [R3] Example: repodex q "git failed"
```

#### Expected p:3 (grep empty page but total is 10)

```text
>hits=30
>idx 15-20/20
-internal/search/search_test.go
188: [R2] require.Contains(t, got, "git failed")
-internal/app/search_q_test.go
218: [R2] "git operation failed",
-internal/search/search_test.go
201: [R2] require.Contains(t, got, "failed git")
-internal/zzz/misc_test.go
5: [R2] t.Log("git")
-internal/zzz/misc_test.go
6: [R2] t.Log("failed")
-internal/zzz/misc_test.go
7: [R2] t.Log("git only")
>grep 0/10
```

### Micro-check (non-authoritative aid)

Expected outputs above are authoritative.

* Ranking is 3 ranks with Tests overriding idxScanSet.
* No global sorting after mixing.
* Paging headers use the consumption formula and reflect borrow (`>idx 7-14/20` on p:2).

## Detailed implementation plan

1. Remove legacy formatting and counters for `q`

* Delete `occ` logic and any `occ=` output.
* Remove JSON output support for `q`.
* Remove ANSI/color and formatting branches used by `q`.
* Remove scope or range output (`start-end@line:`).
* Ensure `q` uses exactly one canonical writer that emits 2 lines per hit (`-path`, then `line: text`).

2. Remove `topk` support and formatting flags from CLI (for `q`)

* Remove parsing of trailing `topk` int for `q`.
* Ensure `repodex q "x" 10` errors clearly (not treated as query text).
* Remove any header output that mentions `topk`.
* Remove `q`-related formatting flags from CLI definitions and help. No compatibility shims.
* Ensure removed flags do not appear in `repodex q -h`.

3. Implement hybrid pipeline (grep-wins dedup, deterministic ranking, mixing, stable paging)

* Convert idx hits and grep hits into a common internal `Entry` model.
* Dedup idx by `(path,line)` against grep before totals and ordering.
* Compute Rank (1/2/3) using:

    * Tests: Go `_test.go` => Rank 2
    * Else if in idxScanSet => Rank 1
    * Else => Rank 3
* Compute MatchRank (High/Mid/Low).
* Build ordered list per stream:

    * Partition by Rank 1..3
    * Within each rank: bucket by MatchRank, sort within buckets, apply 3-2-1 mixing with the fill rule
    * Do not globally sort after mixing
* Implement consumption-based paging with borrow/backfill:

    * On page `p:k`, consume up to 6 from idx and up to 6 from grep, then borrow to cap=12
    * Use the consumption formula for `a-b` headers
    * Never repeat entries across pages

4. Config cleanup

* Reduce user config to `Profiles []string` only.
* Dominant profile is `Profiles[0]`, error if empty.
* Keep `.repodex.ignore` scanning behavior unchanged.

5. Tests

* Add new fixture-based tests that feed fixture entries directly into the pipeline and assert outputs for `p:1..p:3` byte-for-byte against the expected blocks embedded above.
* Tests must not depend on filesystem walk order.
* Remove or rewrite old `q` output tests that depend on scope/range, `topk`, `occ`, colors, JSON, or legacy headers.

## Acceptance criteria

* `repodex q "git failed" p:1..p:3` never repeats entries across pages.
* Grep-wins dedup holds: any `(path,line)` in grep does not appear in idx.
* No scope/range output appears anywhere in `q`.
* Headers match the canonical contract exactly, including borrow behavior and `>grep 0/10` on empty grep page.
* No `topk` support remains for `q` and no `topk=` is printed.
* Formatting and scope flags are removed from the `q` interface (`repodex q -h`).
* Config exposes only `Profiles[]`. `.repodex.ignore` remains active.
* All tests pass.

## Validation steps

* `make test`
* `make install`
* `go run ./cmd/repodex q "git failed" p:1`
* `go run ./cmd/repodex q "git failed" p:2`
* `go run ./cmd/repodex q "git failed" p:3`

## Rules and constraints

* English comments only. No Russian comments.
* No em dashes in any new text.
* Minimal and surgical diffs. No unrelated refactors.
* Preserve existing conventions.
* Ensure modified text files end with a trailing newline.

## Final short summary

Strip `repodex q` down to one canonical plain text output and remove `topk`, scope/range formatting, and all formatting flags. Fix hybrid mode via grep-wins dedup, deterministic 3-rank ordering with MatchRank mixing, and borrow/backfill paging so pages never repeat. Simplify config to only `Profiles[]` while keeping `.repodex.ignore`. Replace legacy `q` tests with fixture-based tests that lock the new contract.

````

```markdown
# checklist.md

- [ ] Docs: remove all mentions of deleted `repodex q` features from README.md and repodex.md (topk, occ, json output, color, no-format, show-score, explain, scope output, and old header formats). Ensure examples match the new canonical output contract.
- [ ] Docs: remove any `q` examples that show scope/range output like `164-208@168:`. `q` must show only `<line>: <text>`.

- [ ] Output surface: remove scope/range hit formatting for `q` (no `start-end@line:` anywhere).
- [ ] Output surface: remove `occ` logic and any `occ=` output.
- [ ] Output surface: remove JSON output for `q` and all ANSI/color/no-format/show-score/explain/scope branches for `q`.
- [ ] Output surface: ensure `q` uses exactly one canonical writer with 2 lines per hit: `-<path>` then `<line>: <text>`.

- [ ] CLI: remove all `topk` support for `q` (no trailing int parsing, no `topk=` output).
- [ ] CLI guard: `repodex q "x" 10` must error clearly and must not treat `10` as query text.
- [ ] CLI: removed formatting flags must not appear in `repodex q -h` and must not be accepted by `q`.

- [ ] Config/ignore: keep `.repodex.ignore` applied to scanning.
- [ ] Config: simplify to only `Profiles[]`; error if empty; dominant profile is `Profiles[0]`.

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
- [ ] Tests: remove or rewrite old `q` output tests asserting legacy formatting/headers.
- [ ] Validation: run `make test`, `make install`, and manual `go run ./cmd/repodex q "git failed" p:1..p:3`.
````
