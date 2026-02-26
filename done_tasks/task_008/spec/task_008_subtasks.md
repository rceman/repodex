1. [ ] Design SQLite schema for popularity scores, hot records, and maintenance metadata.
2. [ ] Implement storage layer reads/writes using tables (top-N friendly queries).
3. [ ] Implement one-time migration from blob KV to tables.
4. [ ] Switch popularity/hot/search integration to new storage APIs.
5. [ ] Add migration and regression tests.
6. [ ] Benchmark/verify no major latency regression in `q/search`.
7. [ ] Run `make test`.
8. [ ] Run `make install`.
