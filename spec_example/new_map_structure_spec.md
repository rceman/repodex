# Spec: Python map/structure support

## Goal
Extend `repodex map` and `repodex structure` to support Python files (`.py`, `.pyi`, `.pyw`) with structured symbol ranges and signatures.

## Scope
- New Python structure extractor under `internal/lang/python`.
- Wire Python extractor into:
  - `internal/app/structure.go` for `repodex structure`.
  - `internal/app/map.go` for `repodex map` output.
- Tests for structure parsing and map integration.

## Structure output requirements
- Output format must match existing `lang.StructureEntry` expectations:
  - `StartLine`, `EndLine`, `Kind`, `Name`, `Signature`, `ReturnType`.
- Output should be deterministic and stable across runs.
- Support both `original` and `compact` structure formats (existing formatter applies).

## Symbols to extract
At minimum:
- `func`/`def` functions (top-level and nested).
- `method` for class methods.
- `class` for class definitions.
- `type` / `alias` for `type` assignments (optional; if too noisy, skip).
- `decorated` defs should resolve to the underlying function/class signature.

## Parsing approach (heuristics, no full AST)
Follow the Go/PHP extractors: use line-based scanning with simple state.

### Inputs
- File content as bytes.
- Normalize newlines using `textutil.NormalizeNewlinesString`.
- Split into lines; track 1-based line numbers.

### Rules
- Detect `class`:
  - Match `class <Name>` at line start after optional whitespace.
  - Extract name and optional base list from `(`...`)`.
  - Signature: `class <Name>(<bases>)` if present, else `class <Name>`.
  - End line: next top-level `class`/`def` at same or lower indent, or EOF.
- Detect `def`:
  - Match `def <Name>(...)` at line start after optional whitespace.
  - If inside class (indent > class indent), mark kind as `method`, else `func`.
  - Signature: full def line stripped of trailing `:`.
  - Return type: if `->` present, capture type string after `->` up to `:`.
  - End line: next def/class at same or lower indent, or EOF.
- Decorators:
  - If line starts with `@` and later a def/class follows at same indent, attach decorators to the next signature.
  - Keep signature as the `def`/`class` line; decorators do not change `Signature` text.
- Nested defs/classes:
  - Support nested ranges via indent tracking.
  - Use a stack of open blocks by indent level.
- Multiline signatures:
  - If a `def`/`class` header spans multiple lines with unbalanced parentheses, keep appending lines until balance returns to zero or EOF.
  - Track paren depth on the header only; ignore strings/comments heuristically.

### Indentation handling
- Use leading whitespace count (tabs treated as 4 spaces).
- A new block starts when a `def`/`class` line ends with `:`.
- Block ends when indentation decreases to <= the block's indent.

## File types and matching
- Support `.py`, `.pyi`, `.pyw`.
- Structure extraction should run only for these extensions.

## Map integration
- `internal/app/map.go`:
  - Add Python to `switch ext` alongside `.go` and `.php`.
  - Use `python.PythonStructureExtractor{}` for structure entries.
- `internal/app/structure.go`:
  - Add `.py/.pyi/.pyw` support to the same switch.

## Tests
### Structure extractor tests
Create `internal/lang/python/structure_test.go` with fixtures:
- Simple class + method.
- Top-level functions with `->` return type.
- Decorated functions/classes.
- Nested functions inside a function.
- Multiline signatures with balanced parentheses.
- `.pyi` style stubs.

Use fixed fixtures in `internal/lang/python/testdata/` similar to Go/PHP.

### Map integration tests
Update `internal/app/map_test.go` fixtures to include a Python file in the test index and expected map output.

## Non-goals
- Full Python AST parsing.
- Type inference or docstring parsing.
- Handling every edge case in Python syntax; aim for practical, stable heuristics.

## Implementation steps
1. Add `internal/lang/python/structure.go` implementing `PythonStructureExtractor`.
2. Add tests and fixtures for Python structure parsing.
3. Wire Python extractor into `internal/app/structure.go` and `internal/app/map.go`.
4. Update map test fixtures to include Python output.
5. Run `make test`, then `make install`, then `repodex sync`.
