# task_dex_005 - Fix format_and_validate failure from invalid golangci-lint config

`make format_and_validate` in repodex currently fails before compact-output concerns can even be assessed.

Observed defect:
- golangci-lint reports `unknown linters: 'stylecheck'`

Required outcome:
- make `make format_and_validate` pass again on a healthy tree
- fix the underlying validation config/tooling issue rather than masking it
- keep the validation command compatible with the universal `make format_and_validate` standard

1. Define implementation steps.
2. Define acceptance criteria.
