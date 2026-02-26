1. [ ] Define exact trigger condition for breadth mode (e.g. many files vs many hits threshold).
2. [ ] Implement one-hit-per-file selection pass for early pages in `q/search` paging logic.
3. [ ] Ensure grep/idx quotas and spillover behavior remain valid.
4. [ ] Preserve hot/pop tie-break ordering within file-first selection.
5. [ ] Add tests for early-page breadth behavior and later-page fallback.
6. [ ] Run `make test`.
7. [ ] Run `make install`.
