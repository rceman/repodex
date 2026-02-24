1. [ ] Load popularity + hot scores once in `runSearch` and compute candidate-path scores lazily.
2. [ ] Apply combined score as a secondary sort key inside existing ranking buckets only.
3. [ ] Preserve current grep/idx quotas and match-quality behavior (no matching logic changes).
4. [ ] Add regression tests showing score-based movement only within same bucket.
5. [ ] Add regression tests for zero/expired scores preserving current ordering.
6. [ ] Add optional debug path/score tracing (hidden env flag) if needed for tuning.
7. [ ] Run `make test` and `make install`.
