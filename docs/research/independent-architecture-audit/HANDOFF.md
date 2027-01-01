# Handoff: independent RepoDex audit for Chief Architect / Devin

**Decision:** accept configured cold-start healing and explicit sync visibility as improvements. **Request changes before designating RepoDex the default or exclusive cross-platform agent reader.** The shortest useful implementation sequence is to fix index truth, true first-run, cross-client reads and strict output/argv. Keep the Go core. Do not start a rewrite, daemon, or second agent benchmark on this evidence.

**Review boundary, UTC:** start 2027-01-01 18:07; evidence rechecked 18:20. Initial main [e6dff2d826ab9c28fec07acba76a20eee4626fc1](https://github.com/rceman/repodex/commit/e6dff2d826ab9c28fec07acba76a20eee4626fc1); [PR #33](https://github.com/rceman/repodex/pull/33) branch `improve/agent-ux` at [bfcca20e1e70ddc125cd65d563dea194b04fe52a](https://github.com/rceman/repodex/commit/bfcca20e1e70ddc125cd65d563dea194b04fe52a), three commits/eight files (+59/−2). Main and PR unchanged at the evidence recheck. Related, separate draft [#32](https://github.com/rceman/repodex/pull/32) at [e3824c210e46c024d86f1401a08230f3fea08f61](https://github.com/rceman/repodex/commit/e3824c210e46c024d86f1401a08230f3fea08f61); not an assumed dependency. This research branch is based directly on the pinned main. No production code/worker branches, releases, Actions or merges were touched. Two early comments for implementation: [initial invariants](https://github.com/rceman/repodex/pull/33#issuecomment-8287541452), [executable reproductions, JSON and grammar](https://github.com/rceman/repodex/pull/33#issuecomment-8287639326).

## Results and remaining boundaries

| Scope | Result / evidence | Boundary |
|---|---|---|
| R01 architecture | [Architecture](ARCHITECTURE-AUDIT.md): worktree→planner→cache/plugins→postings→mixed queries and presentation, state authority and reuse decisions. | Repository tree inventoried; paths traced, not every line executed. |
| R02 agent-native CLI | [Agent efficiency](AGENT-EFFICIENCY.md): three confirmed first-use/output problems; grammar changes when an unrelated empty directory appears. | Evidence for pinned implementation, not a usability survey. |
| R03 tokens/time | [Agent efficiency](AGENT-EFFICIENCY.md): cross-agent suppression costs an extra tool call; budget at the producer; separate bytes, model usage and completion. | Real Codex tokens, pricing and agent wall-time NOT_RUN by design. |
| R04 intelligence | [Search](SEARCH-AND-INDEX-AUDIT.md): measured same-name unrelated declarations, comment as first lexical result, Python grep-only hit, Unicode whole-word false hit. Ext/quality work already in #32. | No claim of global quality from tiny probes; resolved references and corpus recall not established. |
| R05 lifecycle | [Index controls](SEARCH-AND-INDEX-AUDIT.md): three stale-index classes, repair of missing chunks, positive linked-worktree and eight-process (two groups of four) smoke controls. | One successful concurrent schedule; all-interleavings and forced-crash recovery NOT PROVEN. |
| R06 Windows/macOS/Linux | [Platform matrix](CROSS-PLATFORM-AUDIT.md): Linux native executable and offline tests, Windows build prerequisite, Darwin arm64 cross-build. | Native Windows & macOS execution, release install and filesystem contention NOT_RUN independently. |
| R07 dependencies | [Architecture](ARCHITECTURE-AUDIT.md): retain Go; fixed source-build assumptions, tokenizer, SQLite dual-cache and optional Svelte capabilities explain the real burden. | No Rust backend rewrite, dependency migration or new parser. |
| R08 Codex | [Codex integration](CODEX-INTEGRATION.md): small on-demand skill, source-backed CLI/MCP tradeoff, usage accounting and prefix cache caveats. | Local Codex CLI capability inspection, no model invocation. |
| R09 independent PR review | [Evidence table](AGENT-EFFICIENCY.md): helpful changes and contradictory grammar; initial and final hashes identical. | Benchmark baseline percentages are REPORTED, not independently verified. Named benchmark branch was not in the live ref list by the cutoff; no raw paired evidence in #33’s patch. |
| R10 product | [Prioritized backlog](PRIORITIZED-BACKLOG.md), RD-01–11, makes trusted zero-config locators and exact reads the first adoption gate. | No universal replacement or performance claim until real per-platform comparisons. |

## Direct evidence

Native Linux amd64 executable (18,786,459 bytes), SHA-256 `4e6dab0fef6b1b81cfd4774b5fb6d397af247ffdca04f89f1672fd5012f4c678`; `repodex version` confirmed the full candidate SHA. Build with the standard Go toolchain 1.27.5, repository module locks, CGO disabled. Git 2.56.1; local Codex 0.172.0-alpha.2 checked via help only. Isolated fresh temp dirs, disposable Git identities, stdin closed, no outbound network in subsequent CLI controls. Scoped tests and then full `go test -count=1 -mod=readonly ./internal/...` **PASS**; e.g. app 5.997s and store 0.540s are test durations, not CLI timings. No claim that official Make/Rust validation passed. temp-directory index storage disables SQLite pooling by default in [this code](https://github.com/rceman/repodex/blob/bfcca20e1e70ddc125cd65d563dea194b04fe52a/internal/store/sqlite_kv.go#L325-L337); no performance extrapolation. For JSON/search controls that require full tokenization, used the [official encoder table and expected checksum](https://github.com/openai/tiktoken/blob/main/tiktoken_ext/openai_public.py) in a temporary cache, not vendor code in this repo. Negative offline control first used an empty cache.

1. Unconfigured committed Git repo → `files` exit 1, missing .repodex.json, no tracked-file change. Config `{"profiles":["go"]}` and no index → `files` exit 0. Second fresh process with same argv → exit 0, output withheld; third process `files --reread` returned content. A primary checkout and detached linked checkout both created independent readable indexes.
2. Same-HEAD A→B→A after indexing B → restore sync printed successful counts, indexed hash B vs actual A. 201 cached/edited tracked .go files → exactly one stale path, v200.go. Non-ASCII tracked change → stale index hash despite exit 0. Index comparison read the little-endian [files record layout](https://github.com/rceman/repodex/blob/bfcca20e1e70ddc125cd65d563dea194b04fe52a/internal/index/serialize.go#L30-L57), FNV-1a of LF fixture bytes. These are stored index facts; they do not imply all live grep invocations return a stale line.
3. `grep flux blue`: absent vs present **empty** blue/ → same argv one vs zero hits. `1-5 src/m.go --json`: 144 B valid JSON. `1-151 src/m.go --json`: 1,665 B not one JSON value, exit 0. EOF fixture `package p\r\n\r\n\r\n`: lines 2–3 reported out of bounds. `--help` in configured fixture returned exit 1 and “file not found”. No output-byte measurement is a measured LLM-token difference.
4. Mixed-language fixture details and lexical controls: [search report](SEARCH-AND-INDEX-AUDIT.md). One missing generated `chunks.dat` with `files.dat` present: `files --lines` refused with raw OS error. Explicit sync then repaired it. Cross-build after Go platform modules were primed: `GOOS=windows GOARCH=amd64` failed on absent embedded Svelte helper (plain clean Go build, not prescribed helper build); `GOOS=darwin GOARCH=arm64` succeeded, no execution. Two further synchronized Linux groups of four CLI processes in one 60-file worktree (cold listings; then two sync + two listings after six edits) all returned 0; final files-table hashes agreed 60/60. Not a crash/race proof. None of these stand in for native Windows/Mac acceptance.

### Minimal standalone reproduction of freshness and guard controls

Use the pinned executable, Python 3 (audit harness only), Git on PATH and an empty disposable root; this harness creates and removes **only its own temporary directory**. It uses no external remote, dependencies or model. On Windows pass an absolute path to the executable and use the same working-tree configuration as the native agent; this protocol is not a claim that Windows was run here.

~~~python
import os, sys, json, struct, tempfile, subprocess
from pathlib import Path
exe = str(Path(sys.argv[1]).resolve())
with tempfile.TemporaryDirectory() as td:
    root = Path(td); home = root / "home"; home.mkdir()
    env = dict(os.environ, HOME=str(home), XDG_CACHE_HOME=str(home/"cache"),
               GIT_CONFIG_GLOBAL=os.devnull, GIT_CONFIG_NOSYSTEM="1",
               GIT_AUTHOR_NAME="Fixture", GIT_COMMITTER_NAME="Fixture",
               GIT_AUTHOR_EMAIL="unit@example.invalid", GIT_COMMITTER_EMAIL="unit@example.invalid")
    def run(p, *a):
        r = subprocess.run(a, cwd=p, env=env, stdin=subprocess.DEVNULL,
                           capture_output=True, timeout=60)
        return r.returncode, r.stdout.decode("utf8","replace"), r.stderr.decode("utf8","replace")
    def git(p, *a):
        result = run(p, "git", *a); assert result[0] == 0, result
    def repo(name, files):
        p = root/name; p.mkdir(); git(p,"init","-q")
        (p/".gitignore").write_bytes(b".repodex/\n")
        (p/".repodex.json").write_bytes(b'{"profiles":["go"]}\n')
        for n,b in files.items():
            f=p/n; f.parent.mkdir(parents=True,exist_ok=True); f.write_bytes(b)
        git(p,"add","."); git(p,"commit","-qm","fixture"); return p
    def indexes(p):
        b=(p/".repodex/files.dat").read_bytes(); off=4; by={}
        for _ in range(struct.unpack_from("<I",b,0)[0]):
            _,n=struct.unpack_from("<II",b,off); off+=8
            path=b[off:off+n].decode(); off+=n
            _,_,by[path]=struct.unpack_from("<qqQ",b,off); off+=24
        return by
    def fnv(b):
        h=14695981039346656037
        for c in b: h=((h^c)*1099511628211) & ((1<<64)-1)
        return h
    def data(i,label): return f"package p\n\nfunc {label}{i:03d}() {{}}\n".encode()
    p=repo("single",{"src/a.go":data(0,"Before")})
    for args in [("files",),("files",),("files","--reread")]:
        print(args,run(p,exe,*args))
    (p/"src/a.go").write_bytes(data(0,"After")); assert run(p,exe,"sync")[0]==0
    git(p,"restore","src/a.go"); assert run(p,exe,"sync")[0]==0
    print("restored file:",indexes(p)["src/a.go"],fnv((p/"src/a.go").read_bytes()))
    p=repo("many",{f"src/v{i:03d}.go":data(i,"Before") for i in range(201)})
    assert run(p,exe,"sync")[0]==0
    for i in range(201): (p/f"src/v{i:03d}.go").write_bytes(data(i,"After"))
    assert run(p,exe,"sync")[0]==0
    print("stale paths:",[n for n,h in indexes(p).items() if h!=fnv((p/n).read_bytes())])
~~~

## Next handoff, not another implementation assignment

1. Devin can use the two existing comments and RD-01–05 directly. Resolve duplicates against #32, and attach fixture outcomes at the **new** commit before saying a defect is fixed.
2. Consume existing Windows benchmark rows when they appear; label task versions, completeness, cached usage, correctness oracle and fallbacks. If a necessary row never arrives, retain NOT VERIFIED, not 0 or PASS. No rerun unless there is a specific missing decision.
3. Architect decides whether to promote after native release gates and accepted-task measurements, rather than after a preferred percentage is reached. Preserve a clear native-tool fallback.

Stop at independent review. This is a research-only handoff, not authorization to merge or release.

---

## Follow-up disposition — R09 and exact fix-source inspection

Round 1 evidence now published ([benchmark report](https://github.com/rceman/repodex/blob/91146a8f002ad7aef0a26b41bdd48696b5058d39/docs/benchmark/WINDOWS-AGENT-BENCHMARK.md), [20-row TSV](https://github.com/rceman/repodex/blob/91146a8f002ad7aef0a26b41bdd48696b5058d39/docs/benchmark/BENCHMARK-RESULTS.tsv), [production-worker handoff](https://github.com/rceman/repodex/blob/91146a8f002ad7aef0a26b41bdd48696b5058d39/docs/benchmark/HANDOFF.md)) at `91146a8f002ad7aef0a26b41bdd48696b5058d39`. [Independent arithmetic and validity review](AGENT-EFFICIENCY.md#r09-addendum--published-round-1-evidence-2027-01-01) is appended without changing the historical initial snapshot. The table supports an aggregate −24.608% uncached input and −32.150% output *characters*, but +37.37% tool calls, +68.125% execs and +1.007% summed wall; 20/20 correct is the published oracle flag, not independently substantiated task evidence. Control invocation count is unreliable; duplicate-spawn costs and exact oracle/session receipts absent. Devin/Windows Round 1 only. 

**Source recheck** of fix commit(s) `ac730a138a831a3144f00631a506591ecd4b07c6` and latest [PR #33 head](https://github.com/rceman/repodex/commit/96f489eb5e6867d2d71faf907aa73efb7df6ae40). [Worker reply #1](https://github.com/rceman/repodex/pull/33#issuecomment-8287869468) and [reply #2](https://github.com/rceman/repodex/pull/33#issuecomment-8287877157) report Windows tests and direct fixture results; source reviewed independently. No claim to rerun their tests or independently access their native VM.

| Gate | Review |
|---|---|
| RD-01 complete invalidation — PARTIAL | The new [hash fallback](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/app.go#L789-L817) prevents blind path-cache reuse; [snapshot](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/app.go#L683-L727) catches restored known files on a normal noop. **Both ac730a1 and latest head still cap the list at 200**: [producer](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/statusx/statusx.go#L195-L199), [truncating helper](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/statusx/statusx.go#L315-L327), [plan](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/statusx/statusx.go#L218-L226). Extra [display truncation](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/app.go#L1039-L1042) cannot undo upstream loss. 210-file artifact agreement is compatible with per-file hash fallback; “all 210 in rebuild set” not supported by source. [NUL path parsing](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/gitx/gitx.go#L93-L138) handles ordinary Unicode/space cases but comments claim rename old-field skip while the loop strips three chars from **every** field without consuming paired old-name records; untracked directories still condensed. A read/decode error on files.dat yields nil stale paths, so noop can fail open. Noop validates existing known hashes, not complete inventory/cross-file generation. Next gate: inspect actual serialized plan and test every path, corruption/refusal, membership/rename and dirty-revert. |
| RD-02 atomic generation — OPEN | [Files fast path](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/files.go#L18-L34) still considers one table's existence sufficient; [separate publish and metadata](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/app.go#L829-L849) unchanged. Crash/parallel reader snapshot proof absent. `map/files` still do not guarantee freshness merely by finding files.dat. No per-path byte proof guarantees multi-artifact atomicity. |
| RD-03 bootstrap — PARTIAL | [Auto-detection/bootstrap](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/app.go#L640-L712) is useful on a blank configured-capable repo with stdin closed. But [root config/ignore paths](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/store/paths.go#L16-L24) are written, and the unconditional ignore writer can replace an existing tracked `.repodex.ignore` when only config is absent; the narrow no-modified-tracked-files control did not test that. Initial creation may introduce untracked repo files. Bootstrap runs on any stat error, not only not-exist. [Grep-only](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/search_q.go#L64-L82) skips sync then [loads config](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/search_q.go#L157-L170). Do not promise “any command” or no tracked edits. Preserve explicit configuration and ownership; separate local disposable state or honest diagnostic. |
| RD-04 cross-client guard — SOURCE-CONFIRMED fix | [Guard now pass-through](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/read_guard.go#L79-L86); independent first responses no longer depend on shared dedup. Worker reports regression test updated; future optional conditional read must be client-owned. |
| RD-05 strict grammar/JSON — PARTIAL, principal source fixes confirmed | [Strict scope grammar](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/search_q.go#L44-L60) restores one query argument, nonexistent scope errors; [cap metadata on JSON and stderr notice](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/implicit_fetch.go#L143-L163)/[capped branch](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/internal/app/implicit_fetch.go#L183-L205) address the prior case. General producer byte budget, line-coordinate/EOF convention, real unknown-flag/help handling and offline nonessential counting not shown closed. |
| RD-07/09/11 — OPEN/partial | [Skill](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/SKILL.md#L3-L24) implies any repo/command and optional map scope, and [trust section](https://github.com/rceman/repodex/blob/96f489eb5e6867d2d71faf907aa73efb7df6ae40/SKILL.md#L34-L51) claims stale snapshots impossible, universal platform parity and exclusive use despite known gaps; it lacks normal skill frontmatter. Preserve fallback and honest capabilities; no portable binary evidence inferred from claims or cross-build. |

Residual gates posted directly to [PR #33](https://github.com/rceman/repodex/pull/33#issuecomment-8288148419). These are corrections to evidence/acceptance, not a new implementation directive; the owner paused new-feature work. Do not start a parallel implementation or rerun already planned benchmarks. Independent verdict remains **REQUEST CHANGES for default/exclusive-tool readiness**, acknowledges demonstrated narrow fixes and directional performance evidence. Review future evidence against exact SHAs.
