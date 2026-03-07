# task_dex_004 - Reduce max line-range read from 200 to 150

Tighten repodex bounded read behavior by reducing the maximum allowed line-range read from 200 lines to 150 lines.

Required outcome:
- change the enforced max line-range read limit from 200 to 150
- update help/rules/docs/tests that mention the old limit
- keep the behavior explicit and consistent across relevant read surfaces

1. Define implementation steps.
2. Define acceptance criteria.
