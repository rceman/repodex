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

----- custom -----

check multiple extensions support usage + rules for agent ? repodex q "vendor_allow" ext:go,md
```
• Ran repodex q "vendor_allow" ext:go
  └ >hits=2
    >idx 0/0
    … +2 lines
    54: VendorAllow []string `json:"vendor_allow"`
    170: return nil, fmt.Errorf("vendor_allow must be under vendor/: %s", item)

• Ran repodex q "vendor_allow" ext:md
  └ >hits=0
    >idx 0/0
    >grep 0/0
```

need to add lines count info for paths when searching

from
```
repodex q "structureEntries" in:internal/app/structure.go
└ >hits=2
-internal/app/structure.go
17: entries, err := structureEntries(root, path)
30: func structureEntries(root, path string) ([]lang.StructureEntry, error) {
```

to
```
repodex q "structureEntries" in:internal/app/structure.go
└ >hits=2
-internal/app/structure.go:80
17: entries, err := structureEntries(root, path)
30: func structureEntries(root, path string) ([]lang.StructureEntry, error) {
```

agent problem following rules

• Ran repodex 1-160 internal/app/search_q_test.go
└ >etag=51343d3403e4b53e lines=215
1:package app
… +157 lines
159:    idxExts := map[string]struct{}{
160:        "go": {},

• Ran repodex 160-240 internal/app/search_q_test.go
└ range out of bounds 160-240