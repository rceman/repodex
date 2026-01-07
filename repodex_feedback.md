- Task: visibility into indexed scope
- Timestamp: 2026-01-06 23:20
- Cmd (exact):
    - repodex q usage
- Issues:
    - hard to tell which extensions/ignores are active for indexing and search
- Improvements:
    - add a `repodex info` command to print active profiles, indexed extensions, and effective ignores

- Task: oversized range read instead of map bounds
- Timestamp: 2026-01-06 23:20
- Cmd (exact):
    - repodex 460-780 internal/app/app.go
- Issues:
    - read a large range without using map snapshot to bound the function; could have used smaller targeted range
- Improvements:
    - add a guardrail to prefer map ranges for function-scoped reads and avoid large ad-hoc slices


# ----
support for reading out of bounds:

Ran repodex 1-80 internal/config/config_test.go
└ range out of bounds 1-80

should read 1-<max_line> instead of 1-80 if range is <= 200 lines, else print: run `repodex <path>` range>200


# ----

remove : from lines

ran repodex q "Config{" in:internal
└ >hits=65 next=p:2
-internal/app/app.go:882
337: userCfg := config.UserConfig{Profiles: profiles}
-internal/app/config_helpers.go:23
16: return config.Config{}, err
20: return config.Config{}, err