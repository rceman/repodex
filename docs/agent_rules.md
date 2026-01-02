# Agent rules

- If `status.dirty` is true, run `sync` before searching.
- Perform `search` first, then call `fetch` for specific chunk ids you want to inspect.
- Russian queries are handled by the agent: derive English keywords first and send only English text to the tool.
