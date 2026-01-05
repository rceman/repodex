package cli

import (
	"fmt"
	"strconv"
	"strings"
)

// Command represents parsed CLI input.
type Command struct {
	Action            string
	Subcommand        string
	JSON              bool
	Force             bool
	Q                 string
	Path              string
	FilterKind        string
	WordsOnly         bool
	MatchCase         bool
	ExtFilter         string
	ExtFilterProvided bool
	Page              int
	FilesGlob         string
	FilesExt          string
	FilesExtProvided  bool
	FilesLimit        int
	IDs               []uint32
	MaxLines          int
	MapMode           string
}

// Parse converts argv into a Command description.
func Parse(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{}, fmt.Errorf("missing command")
	}
	cmd := args[0]
	switch cmd {
	case "init":
		c := Command{Action: "init"}
		for _, a := range args[1:] {
			if a == "--force" {
				c.Force = true
			} else {
				return Command{}, fmt.Errorf("unknown flag %s", a)
			}
		}
		return c, nil
	case "status":
		c := Command{Action: "status"}
		for _, a := range args[1:] {
			if a == "--json" {
				c.JSON = true
			} else {
				return Command{}, fmt.Errorf("unknown flag %s", a)
			}
		}
		return c, nil
	case "sync":
		if len(args) > 1 {
			return Command{}, fmt.Errorf("unknown flag %s", args[1])
		}
		return Command{Action: "sync"}, nil
	case "scan":
		if len(args) > 1 {
			return Command{}, fmt.Errorf("unknown flag %s", args[1])
		}
		return Command{Action: "sync"}, nil
	case "q":
		c := Command{Action: "search"}
		if len(args) < 2 {
			return Command{}, fmt.Errorf("missing query")
		}
		rest := args[1:]
		for _, token := range rest {
			if strings.HasPrefix(token, "--") {
				return Command{}, fmt.Errorf("flags are not supported for q: %s", token)
			}
		}
		filtered := make([]string, 0, len(rest))
		pageSet := false
		for _, token := range rest {
			lower := strings.ToLower(token)
			if strings.HasPrefix(lower, "p:") {
				raw := strings.TrimPrefix(token, "p:")
				page, err := strconv.Atoi(raw)
				if err != nil || page < 1 {
					return Command{}, fmt.Errorf("invalid p:%s", raw)
				}
				if pageSet {
					return Command{}, fmt.Errorf("duplicate page argument p:%d", page)
				}
				c.Page = page
				pageSet = true
				continue
			}
			if strings.HasPrefix(lower, "ext:") {
				c.ExtFilter = token[len("ext:"):]
				c.ExtFilterProvided = true
				continue
			}
			filtered = append(filtered, token)
		}
		rest = filtered
		for len(rest) > 0 {
			token := rest[len(rest)-1]
			switch strings.ToLower(token) {
			case "dec", "use":
				if c.FilterKind != "" && c.FilterKind != strings.ToLower(token) {
					return Command{}, fmt.Errorf("cannot combine dec and use filters")
				}
				c.FilterKind = strings.ToLower(token)
				rest = rest[:len(rest)-1]
			case "w":
				c.WordsOnly = true
				rest = rest[:len(rest)-1]
			case "cc":
				c.MatchCase = true
				rest = rest[:len(rest)-1]
			default:
				rest = rest[:]
				goto parseQuery
			}
		}
	parseQuery:
		if len(rest) >= 2 {
			if _, err := strconv.Atoi(rest[len(rest)-1]); err == nil {
				return Command{}, fmt.Errorf("trailing numeric argument is not supported for q; quote it if it is part of the query")
			}
		}
		c.Q = strings.Join(rest, " ")
		if c.Q == "" {
			return Command{}, fmt.Errorf("missing query")
		}
		return c, nil
	case "fetch":
		c := Command{Action: "fetch"}
		i := 1
		for i < len(args) {
			switch args[i] {
			case "--ids":
				if i+1 >= len(args) {
					return Command{}, fmt.Errorf("missing value for --ids")
				}
				raw := strings.Split(args[i+1], ",")
				for _, r := range raw {
					r = strings.TrimSpace(r)
					if r == "" {
						continue
					}
					id, err := strconv.ParseUint(r, 10, 32)
					if err != nil {
						return Command{}, fmt.Errorf("invalid id %s", r)
					}
					c.IDs = append(c.IDs, uint32(id))
				}
				i += 2
			case "--max_lines":
				if i+1 >= len(args) {
					return Command{}, fmt.Errorf("missing value for --max_lines")
				}
				val, err := strconv.Atoi(args[i+1])
				if err != nil {
					return Command{}, fmt.Errorf("invalid max_lines %s", args[i+1])
				}
				if val < 0 {
					return Command{}, fmt.Errorf("max_lines must be non-negative")
				}
				c.MaxLines = val
				i += 2
			default:
				return Command{}, fmt.Errorf("unknown flag %s", args[i])
			}
		}
		if len(c.IDs) == 0 {
			return Command{}, fmt.Errorf("missing required --ids")
		}
		return c, nil
	case "list":
		if len(args) != 2 {
			return Command{}, fmt.Errorf("usage: repodex list <path>")
		}
		return Command{Action: "list", Path: args[1]}, nil
	case "structure":
		if len(args) != 2 {
			return Command{}, fmt.Errorf("usage: repodex structure <path>")
		}
		return Command{Action: "structure", Path: args[1]}, nil
	case "map":
		if len(args) == 1 {
			return Command{Action: "map"}, nil
		}
		if args[1] != "snapshot" {
			return Command{}, fmt.Errorf("usage: repodex map [snapshot [sync]]")
		}
		if len(args) == 2 {
			return Command{Action: "map", MapMode: "snapshot"}, nil
		}
		if len(args) == 3 && args[2] == "sync" {
			return Command{Action: "map", MapMode: "snapshot_sync"}, nil
		}
		return Command{}, fmt.Errorf("usage: repodex map [snapshot [sync]]")
	case "files":
		c := Command{Action: "files"}
		i := 1
		for i < len(args) {
			arg := args[i]
			if strings.HasPrefix(arg, "--") {
				switch arg {
				case "--ext":
					if i+1 >= len(args) {
						return Command{}, fmt.Errorf("missing value for --ext")
					}
					c.FilesExt = args[i+1]
					c.FilesExtProvided = true
					i += 2
				case "--limit":
					if i+1 >= len(args) {
						return Command{}, fmt.Errorf("missing value for --limit")
					}
					val, err := strconv.Atoi(args[i+1])
					if err != nil {
						return Command{}, fmt.Errorf("invalid limit %s", args[i+1])
					}
					if val <= 0 {
						return Command{}, fmt.Errorf("limit must be positive")
					}
					c.FilesLimit = val
					i += 2
				default:
					return Command{}, fmt.Errorf("unknown flag %s", arg)
				}
				continue
			}
			if c.FilesGlob != "" {
				return Command{}, fmt.Errorf("unexpected argument %s", arg)
			}
			c.FilesGlob = arg
			i++
		}
		return c, nil
	case "index":
		if len(args) < 2 {
			return Command{}, fmt.Errorf("missing index subcommand")
		}
		sub := args[1]
		switch sub {
		case "sync":
			return Command{Action: "index", Subcommand: "sync"}, nil
		case "status":
			parsed := Command{Action: "index", Subcommand: "status"}
			if len(args) > 2 {
				for _, a := range args[2:] {
					if a == "--json" {
						parsed.JSON = true
					} else {
						return Command{}, fmt.Errorf("unknown flag %s", a)
					}
				}
			}
			return parsed, nil
		default:
			return Command{}, fmt.Errorf("unknown index subcommand %s", sub)
		}
	case "version":
		if len(args) > 1 {
			return Command{}, fmt.Errorf("unknown flag %s", args[1])
		}
		return Command{Action: "version"}, nil
	default:
		return Command{}, fmt.Errorf("unknown command %s", cmd)
	}
}
