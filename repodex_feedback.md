- Task: directory listing via `repodex files`
- Timestamp: 2026-01-06 23:20
- Cmd (exact):
    - repodex files internal/profile
- Issues:
    - directory path argument returns no output, unclear if supported
- Improvements:
    - document that `repodex files` expects globs, or treat directory paths as `<dir>/**` automatically
    - include line counts in `repodex files` output to reduce `repodex <path> info` calls

- Task: visibility into indexed scope
- Timestamp: 2026-01-06 23:20
- Cmd (exact):
    - repodex q usage
- Issues:
    - hard to tell which extensions/ignores are active for indexing and search
- Improvements:
    - add a `repodex info` command to print active profiles, indexed extensions, and effective ignores

----- custom -----

check multiple extensions support usage + rules for agent ? repodex q "vendor_allow" ext:go,md
```

- Task: oversized range read instead of map bounds
- Timestamp: 2026-01-06 23:20
- Cmd (exact):
    - repodex 460-780 internal/app/app.go
- Issues:
    - read a large range without using map snapshot to bound the function; could have used smaller targeted range
- Improvements:
    - add a guardrail to prefer map ranges for function-scoped reads and avoid large ad-hoc slices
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

hude read? 

```
• Ran repodex q "UserConfig" ext:go
  └ >hits=22 next=p:2
    >idx 0/0
    … +14 lines
    101: // LoadUserConfig reads a user config from disk and returns the parsed config along with raw bytes.
    102: func LoadUserConfig(path string) (UserConfig, []byte, error) {

• Ran repodex 460-780 internal/app/app.go
  └ >etag=9d8c1fc36651ecf9
    460:    }
    … +318 lines
    779:
    780:func applyGitInfo(resp *StatusResponse, info statusx.GitInfo) {
```
