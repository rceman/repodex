# RepoDex — Agent Experience (first-person, Windows)

Author: Devin (lead session), 2027-01-01. Written from direct use during the audit — before/without looking at worker results, to keep impressions uncontaminated.

## What became easier

- **Structure-before-content reading.** `repodex map internal/app` compresses a ~1000-line Go file into a one-line-per-symbol index with line ranges. This is the single biggest win: I stopped reading whole files "to see what's inside" and started reading precise ranges instead. This is exactly the token saving the tool promises, and it is real.
- **`symbol` is the killer feature for targeted edits.** `repodex symbol <path> <line>` printing the enclosing function with minimal context is faster and tighter than any grep+sed dance I would do in PowerShell.
- **Self-measuring output.** Every response carries `tokens<N>`. As an agent I can budget; no other tool in my belt does this.
- **Range reads that clamp intelligently** (out-of-range spans fall back to `1-<max>` with a hint) instead of dumping or erroring.

## What is uncomfortable

- **The read-guard punishes legitimate verification loops.** During the audit I re-ran an identical `grep` to compare output with ground truth and got the duplicate message instead of data. I understand the intent (agents do re-read wastefully), but as the user it feels like the tool second-guesses me. There is no way to ask "are you sure?" other than appending `--reread` — fine — but I had to *know* that flag exists; the message does tell me, so this is minor. Still: the guard fires on *identical output*, and identical output is sometimes exactly what you need (e.g. checking nothing changed).
- **Multi-term search semantics are unpredictable.** `search readGuard cache` → `hits=0`; `search "read guard cache" internal` → `hits=673`; `search read guard` → `hits=0`. I still do not know what the query model is (AND? OR? substring vs token? per-line or per-chunk?). An agent cannot form a reliable mental model, so search usage becomes superstition: try one form, if 0 hits try another. Each retry is a wasted round-trip — the exact waste the tool is meant to eliminate.
- **Silent commands.** `sync` prints nothing. After running it on a fresh clone I genuinely did not know whether it worked until `files` succeeded. One line (`indexed 176 files, 864 chunks, 3449 terms in 3.2s`) would close the loop.
- **Error messages leak OS internals.** `open C:\…\.repodex\files.dat: The system cannot find the path specified` tells me nothing about what to do. The fix is one line of UX: catch and re-word.

## Where I fell back to PowerShell/bash anyway

- **Editing.** repodex is read-only — expected, fine.
- **`git` operations** — out of scope by design.
- **Comparing/verifying.** When I needed ground truth (`grep -rn` with exact expectation of N hits) I reached for rg because repodex search semantics are opaque (see above) — I could not trust a count I do not understand. This is the crucial fallback: the moment verification matters more than exploration, opacity costs more than verbosity.
- **Anything outside the indexed corpus** (config files? docs are partially covered; non-indexed extensions unknown without checking).

## Missing capabilities (wishlist, prioritized by pain)

1. Predictable, documented search semantics (one-line summary in `rules`: how terms combine, what a hit is, how ranking works).
2. `sync` output line on success.
3. Missing-index actionable errors everywhere (`run repodex sync first` or auto-sync like `search` already does — inconsistent today: `search` auto-syncs, `files` does not).
4. A `refs`/`usages` command — "all usages of symbol X" is the single most frequent agent operation, and today the only path is `search <name> --exact` which is substring-scan quality, not reference-resolution quality. Even a good approximation (exact-identifier + word-boundary) documented as such would do.
5. Windows-native distribution: prebuilt binary + one-line install. The Rust+Go double toolchain build is beyond what any agent should have to do to *use* a CLI tool.

## Zero Configuration assessment

Not there yet. A fresh agent on a fresh clone must currently: (a) know the binary exists — no standard install location; (b) know `.repodex.json` is config but not index; (c) know to run `sync` — nothing tells them; (d) know that `files` failing with a path error means "not indexed yet". Four pieces of implicit knowledge before first successful use. Each is individually small; together they are a wall. The fixes are all cheap (documented in OPTIMIZATION-BACKLOG).

## Would I use it by default?

For exploration and structure orientation: **yes, already** — the map/symbol/range-read triad is better than my default tooling even in its current state. For search: not until semantics are documented and consistent. For verification/ground-truth: no — I need predictable counts, so rg stays.
