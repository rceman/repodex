## Subtask 1: Cleanup and refactor prep for new q pipeline

Goal: remove legacy surfaces and simplify inputs so the new hybrid pipeline can land cleanly.

### Scope
- Remove `q` legacy output features: JSON, colors, formatting flags, scope/range prefixes, `occ`, and any topk output.
- Remove `q` topk parsing, help text, and any `topk` output.
- Ensure `repodex q "x" 10` errors and does not treat `10` as query text.
- Simplify config to `Profiles []string` only, with clear error if empty.
- Keep `.repodex.ignore` behavior intact.
- Update docs to remove all references to deleted `q` features.

### Deliverables
- CLI parsing for `q` accepts only query text, `dec/use`, `w`, `cc`, and `ext:<spec>`.
- `q` output code path uses a single canonical writer (two lines per hit: `-path` then `line: text`) and no formatting branches.
- Config format accepts only `Profiles` and rejects empty profiles.
- Docs and help updated to reflect only the canonical `q` interface/output.

### Exit criteria
- No `topk` in CLI parsing, output, or help for `q`.
- No JSON, color, formatting flags, `occ`, or scope/range output for `q`.
- `.repodex.ignore` still applied.
- Docs contain no legacy `q` examples or features.

