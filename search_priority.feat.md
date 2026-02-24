1. [ ] Split the feature into two commands and two data layers: `repodex popularity` (git-only baseline, persistent across clones) and `repodex hot` (recent local usage), then later reuse both in `repodex search` / `repodex q` ordering.
2. [ ] Define score model explicitly:
   `pop_git_score` = derived only from Git history (no filesystem `atime/ctime`), `hot_local_score` = local recency-based usage signal, `rank_score = hot_local_score*1.0 + pop_git_score*W` (default `W=0.35`) for `repodex hot` and later search tie-breaking.
3. [ ] Implement `repodex popularity` storage in `.repodex` (prefer SQLite KV reuse) with:
   per-path git popularity score, optional commit-count metadata, and sync metadata including `last_processed_commit` (full hash), schema version, and last sync timestamp.
4. [ ] Implement `repodex popularity sync` (new explicit command) with git-history sync rules:
   first run (no data) -> full history scan builds `pop_git_map`, stores scores + `last_processed_commit=HEAD`;
   next run -> if stored commit equals current `HEAD`, no-op;
   else check ancestry (`git merge-base --is-ancestor <stored> <HEAD>`): if ancestor, incremental update over `<stored>..HEAD`; if not ancestor (rebase/reset/branch switch/force update), rebuild full map.
5. [ ] Define popularity scoring from Git commits (v1, performance-first):
   count file touches from commits, apply commit-recency weighting (optional simple bucket weights), cap per-file score, ignore deleted paths unless reintroduced, and normalize to stable score range used by `repodex popularity` / `repodex hot`.
6. [ ] Define when popularity sync runs:
   manual `repodex popularity sync` for development and explicit control;
   optional auto-sync on `repodex popularity` / `repodex hot` / `repodex search` only if `HEAD` changed since stored `last_processed_commit` (fast no-op path when unchanged).
7. [ ] Add `repodex popularity` command (view command) with paging/filter support and stable output showing:
   `path`, `pop_git_score`, optional commit-touch count, and metadata header (`last_processed_commit`, sync time, whether output is stale/current).
8. [ ] Implement `repodex hot` local store and scoring as a separate layer (do not mix into git popularity data):
   fast-decay `hot_local_score`, `last_seen`, bounded records, lazy decay, caps, prune-on-write, and per-file dedup cooldown.
9. [ ] Define `hot` defaults and cooldown (v1):
   `hot_half_life=3h`, `max_score_hot=8.0`, `min_score_threshold=0.05`, `max_hot_records=512`, dedup cooldown `30s` per file + event class.
10. [ ] Define `hot` event weights (v1):
   `read_range` and path-preview reads -> `hot +1.0`
   `symbol` -> `hot +0.6`
   optional future `files` direct single-file resolution -> `hot +0.15`
11. [ ] Hook `hot` bumps into file-access commands only (high signal, local intent), writing only after successful output and normalizing paths to repo-relative slash paths.
12. [ ] Implement the command trigger matrix (v1) for `hot_local_score` increases:
   `repodex <line|start-end> <path>` -> YES
   `repodex <path>` / `repodex <path> p:<k>` / `repodex <path> N` / `repodex <path> -N` -> YES
   `repodex symbol <path> <line>` -> YES
   `repodex q/search/grep` -> NO direct file bump (avoid self-reinforcing result exposure)
   `repodex files/map/map snapshot/map snapshot sync/etag/hash/tokens/rules/status/sync/index/init/update/version` -> NO in v1
13. [ ] Define `repodex hot` output modes and defaults as the combined ranking/debug surface:
   default output shows `path`, `rank_score`, `hot_local_score`, `pop_git_score`, `last_seen`; optional `--by=hot|pop|rank|recent`; default page size `20`; optional path/ext filters.
14. [ ] Add `repodex popularity` tests:
   full-history bootstrap, incremental sync from `last_processed_commit`, no-op when `HEAD` unchanged, ancestor-check rebuild path on rewritten history, paging/filter output, and deterministic scoring fixtures.
15. [ ] Add `repodex hot` tests:
   decay math, persistence round-trip, cooldown dedup, top-N ordering, prune behavior, and combined rendering with stubbed popularity data.
16. [ ] Integrate `pop_git_score + hot_local_score` into `repodex search` / `repodex q` only after both commands are stable:
   load candidate path scores once, compute decayed hot lazily, and apply combined score as a secondary sort key inside existing match/rank buckets (do not change matching logic or grep/idx quotas).
17. [ ] Add search-ordering regression tests proving boosted/ popular files move up only within the same bucket and zero/absent scores preserve current ordering.
18. [ ] Document the clone/revisit behavior clearly:
   fresh clone -> `hot` is empty but `popularity` can be rebuilt from git;
   long-idle same clone -> `hot` fades, `popularity` remains useful;
   no filesystem timestamps (`atime/ctime`) are used.
