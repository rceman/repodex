# Codex integration: CLI first, small skill on demand

**Decision (RD-11):** let a Codex agent call the native read-only commands when they fit the question; do not make a local MCP server, full rules dump, unconditional sync, or indexing the whole tree a prerequisite to opening one known file. Keep the existing shell/native-file fallback until correctness and native platform gates pass.

## Proposed minimal SKILL.md, not installed by this audit

~~~markdown
---
name: repodex
description: Locate code and read a small enclosing range in a Git worktree with RepoDex.
---
For a name, run repodex search "one query" with an existing path when known.
For a path and line, read repodex N-M path; for a small enclosing declaration use repodex symbol path N.
Use repodex files for paths, repodex map src for an actual subtree. Do not initialize on every task.
If another session suppressed output, retry once with --reread. If stale or unavailable, verify with native tools.
Never treat a lexical hit as a proven reference. Stop when you have the evidence.
~~~

This proposed body including frontmatter and its final LF is 592 UTF-8 bytes (ASCII). The pinned [embedded rules file](https://github.com/rceman/repodex/blob/bfcca20e1e70ddc125cd65d563dea194b04fe52a/internal/app/rules.md) is **2,833 bytes**. This compares two artifacts, not two model-token traces; the complete rules remain useful on demand, and the proposed short skill does not claim to replace all of them. [Codex skills](https://learn.chatgpt.com/docs/build-skills) support loading the workflow on demand. A short, precise description matters more than adding more commands to the startup prompt. Do not inject a generated repo map, git status, index timestamps, mutable host paths or last search output into global instructions.

## Concrete agent protocol

| Agent has | Use | Stop / recover |
|---|---|---|
| Known path and small range | `repodex 24-42 internal/app/files.go` | Read the range, then stop. Plain text avoids the current oversized JSON path. Verify native file directly if the tool reports an inconsistent range/line or needs missing tokenizer data. |
| A symbol name, no path | `repodex search "ensureIndex" internal/app --exact --case` | Inspect first useful locator; optionally `repodex symbol internal/app/files.go 22` for context. Do not page through everything or assume callers are resolved usages. |
| Only a target subsystem | `repodex files`, then `repodex map internal/app` if a directory outline helps | A broad map can be larger than necessary. Use a real subtree: [the pinned map rejects root-valued paths](https://github.com/rceman/repodex/blob/bfcca20e1e70ddc125cd65d563dea194b04fe52a/internal/app/app.go#L375-L386). Do not prescribe `map .`. |
| Empty result or output suppressed | Check scope spelling, the index state or use live native search. Current workaround for shared guard is `--reread`. | Do not keep changing query syntax or rerun sync blindly. Distinguish unresolved evidence from an actual “no references” result. |
| Many disjoint reads | First coalesce adjacent ranges. Use only a bounded batch if added and shown beneficial; otherwise use scalar calls. | Per response ID, same bytes/semantics and diagnostics as scalar. A missing item is never an empty hit. |

Windows invocation: pass arguments as arguments, e.g. in PowerShell `& repodex search 'read guard' 'internal/app'`. That is a proposed usage example, **not** a native Windows execution in this audit. Dynamic positional scope detection in #33 still needs the deterministic CLI contract described in [agent efficiency](AGENT-EFFICIENCY.md). Use one tool answer with source coordinates rather than wrapping output in a second prose summary before the agent sees it.

## CLI versus MCP, and what “caching” means here

- CLI: no long-lived service to install, easy native fallback, inspect exact stdout/stderr/exit, same command for a human and agent. Costs: process startup, Windows shell/argv friction, repeated metadata/index opens. Push down scope and make first-read semantics work before optimizing process startup.
- An optional thin local MCP adapter could amortize process startup and keep bounded snapshot handles if repeated short reads dominate. It would also add registration, protocol startup, tool-schema context and server state/lifetime. [Codex MCP](https://learn.chatgpt.com/docs/extend/mcp?surface=cli) describes the client/server contract; it does not prove a speedup for RepoDex. Reuse the same query/read core and response budget. No server implementation or MCP install proposed until a paired test isolates a benefit over the **fixed CLI**.
- A file index cache, OS page cache, RepoDex read guard and model prompt cache solve four different problems. [OpenAI prompt caching](https://developers.openai.com/api/docs/guides/prompt-caching) depends on matching prefixes. Keep stable shared instructions first, dynamic task data after; do not claim a hit, a fixed discount, or saved output tokens merely from a shorter skill. Record cached usage as reported. A match in a global repo cache cannot establish the model already has the text in context.

**Verification boundary:** on the audit host `codex-cli 0.172.0-alpha.2`, `codex exec --help` advertised `--json` JSONL, and `codex mcp --help` listed server management. [Noninteractive guide](https://learn.chatgpt.com/docs/non-interactive-mode) describes event streaming. No Codex model, MCP server, billing session or duplicate Windows A/B was started. If product owners later compare transports: same accepted tasks/fixtures, exact tool+model version, balanced order, equivalent content budgets, native and warm/cold startup, capability discovery overhead, total calls/retries, actual cached/uncached usage, time to accepted answer. Release the simplest transport that wins on completed tasks.
