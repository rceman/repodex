# tokens.go feature plan: token count cache

1. [ ] Define cache format and storage location: prefer a compact binary file at `.repodex/tokens_cache.dat` with atomic temp+rename writes.
2. [ ] Cache keys should include `relPath`, `size`, `mtime`, and `hash64` from index metadata (avoid extra hashing).
3. [ ] On `repodex tokens` list runs, read the cache once and only recompute counts for entries with cache misses or mismatched metadata.
4. [ ] For exact file mode, still compute live if the cache entry is stale; otherwise reuse cached count.
5. [ ] Decide how to handle missing cache for binary/UTF-8 failures (store a skip marker or omit).
6. [ ] Persist updated cache after a successful run (atomic write).
7. [ ] Add tests for cache hits, invalidations, and persistence.
8. [ ] Update docs to mention caching behavior and how to clear it.
