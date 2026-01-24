# Spec: Python profile support

## Goal
Add a first-class Python profile that can be selected by config and discovered by auto-detection. The profile should:
- detect Python projects using common manifests and/or `.py` file counts,
- include Python files in indexing/search,
- apply sensible scan ignores and tokenization rules,
- integrate with existing profile registry and detection tests.

## Scope
- New profile implementation in `internal/profile/python_profile.go`.
- New tests in `internal/profile/python_profile_test.go`.
- Registry update to include the Python profile.
- Documentation updates if needed (README or repodex.md).

## Profile ID
- ID: `python`

## Detection strategy
Follow existing profile patterns (Go/TS/JS/PHP):
1. **Manifest-based detection** (strong signals):
   - `pyproject.toml`
   - `requirements.txt`
   - `setup.py`
   - `setup.cfg`
   - `Pipfile`
   - `poetry.lock`
   - `environment.yml` (optional: conda usage)
2. **File count fallback**:
   - Count `.py` files with a limit (e.g., `pythonCountLimit = 1000`).
   - If count is above a threshold (e.g., `pythonThreshold = 5`), treat as matched.
3. **Detection depth**:
   - For manifest discovery, allow shallow scan (depth 2-3).
   - For `.py` count, use `countFilesWithExtensions` with skip dirs.
4. **Skip dirs**:
   - Use `DefaultProfileDetectionSkipDirs` as the base.
   - Add Python-specific skips during detection: `.venv`, `venv`, `env`, `.tox`, `.mypy_cache`, `.pytest_cache`, `.ruff_cache`, `__pycache__`, `build`, `dist`.
5. **Outcome**:
   - If any manifest is found, set `Matched = true` with reason listing which manifest(s).
   - If no manifest but `.py` count >= threshold, matched with reason about count.
   - If nothing found, `Matched = false` with `MatchCount` set to file count.

## Rules for indexing/tokenization
### IncludeExt
- Include `.py`, `.pyi`, `.pyw`.

### ScanIgnore
Include typical Python build/test artifacts:
- `**/__pycache__/`
- `**/*.pyc`
- `**/*.pyo`
- `**/*.pyd`
- `.venv/`, `venv/`, `env/`
- `.tox/`
- `.mypy_cache/`
- `.pytest_cache/`
- `.ruff_cache/`
- `build/`, `dist/`, `*.egg-info/`
- `.eggs/`

### Tokenize rules
- `PathStripExts`: `.py`, `.pyi`, `.pyw`
- Optional `StopWords`: Python keywords + builtins
  - Keywords: `and, as, assert, break, class, continue, def, del, elif, else, except, False, finally, for, from, global, if, import, in, is, lambda, None, nonlocal, not, or, pass, raise, return, True, try, while, with, yield`
  - Consider excluding builtins if too noisy (`self`, `cls`, etc.).

## Registry integration
- Update `internal/profile/registry.go` to include `newPythonProfile()` in the registry slice.
- Ensure ordering is consistent with existing profiles (Go/TS/JS/PHP/Node).

## Tests
Create `internal/profile/python_profile_test.go`:
- **Manifest detection**:
  - pyproject.toml present => matched.
  - requirements.txt present => matched.
  - setup.py / setup.cfg present => matched.
  - Pipfile / poetry.lock present => matched.
- **Count detection**:
  - Threshold (e.g., 5 `.py`) => matched.
  - Below threshold and no manifest => not matched.
- **Skip directories**:
  - `.venv`/`__pycache__` should not count toward `.py` detection threshold.
- Validate `MatchCount` and `Reason` text is stable enough for tests (avoid brittle exact strings; check substrings).

## Documentation
- If documented list of profiles exists, add `python`.
- Include mention of extensions and typical ignores in README/repodex.md if needed.

## Implementation steps
1. Add `internal/profile/python_profile.go` with `pythonProfile` type, `ID()`, `Detect()`, `Rules()`.
2. Add `newPythonProfile()` to registry.
3. Add tests to `internal/profile/python_profile_test.go`.
4. Update docs if necessary.
5. Run `make test`, `make install`, `repodex sync`.
