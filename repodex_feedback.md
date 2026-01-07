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


nado fixnutj. esli repodex map snapshot sync budet vivoditj bolwe strok 4em repodex map - to mi dolzhni vernutj tekst dlja agent:
> run repodex map

• Ran repodex map snapshot sync
└ @@ -cmd/repodex/main.go
- 9-12: func main()
… +1598 lines
+ 93-109 func TestTokenizerDropsHexAndNumericTokens t *testing.T
+ lines=313

• Ran repodex map
└ >map_hash=388ad35184c1c4c1
-cmd/repodex/main.go:12
… +807 lines
280-304 func TestTokenizerEscapedBacktickDoesNotCloseTemplate t *testing.T
306-313 func contains tokens []string want string bool
