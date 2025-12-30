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
	Stdio             bool
	Q                 string
	Path              string
	TopK              int
	Page              int
	QMode             bool
	QBackend          string
	FilterKind        string
	WordsOnly         bool
	MatchCase         bool
	ExtFilter         string
	ExtFilterProvided bool
	FilesGlob         string
	FilesExt          string
	FilesExtProvided  bool
	FilesLimit        int
	IDs               []uint32
	MaxLines          int
	Score             bool
	NoFormat          bool
	Explain           bool
	Scope             bool
	NoScope           bool
	Color             string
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
	case "search":
		c := Command{Action: "search", Color: "auto"}
		i := 1
		for i < len(args) {
			switch args[i] {
			case "--q":
				if i+1 >= len(args) {
					return Command{}, fmt.Errorf("missing value for --q")
				}
				c.Q = args[i+1]
				i += 2
			case "--top_k":
				if i+1 >= len(args) {
					return Command{}, fmt.Errorf("missing value for --top_k")
				}
				val, err := strconv.Atoi(args[i+1])
				if err != nil {
					return Command{}, fmt.Errorf("invalid top_k %s", args[i+1])
				}
				if val < 0 {
					return Command{}, fmt.Errorf("top_k must be non-negative")
				}
				c.TopK = val
				i += 2
			case "--json":
				c.JSON = true
				i++
			case "--no-format":
				c.NoFormat = true
				i++
			case "--score":
				c.Score = true
				i++
			case "--explain":
				c.Explain = true
				i++
			case "--scope":
				c.Scope = true
				i++
			case "--no-scope":
				c.NoScope = true
				i++
			case "--no-color":
				c.Color = "never"
				i++
			case "--color":
				if i+1 >= len(args) {
					return Command{}, fmt.Errorf("missing value for --color")
				}
				c.Color = strings.ToLower(args[i+1])
				switch c.Color {
				case "auto", "always", "never":
				default:
					return Command{}, fmt.Errorf("invalid color mode %s (expected auto|always|never)", args[i+1])
				}
				i += 2
			default:
				if strings.HasPrefix(args[i], "--color=") {
					c.Color = strings.ToLower(strings.TrimPrefix(args[i], "--color="))
					switch c.Color {
					case "auto", "always", "never":
					default:
						return Command{}, fmt.Errorf("invalid color mode %s (expected auto|always|never)", strings.TrimPrefix(args[i], "--color="))
					}
					i++
					continue
				}
				return Command{}, fmt.Errorf("unknown flag %s", args[i])
			}
		}
		if c.Q == "" {
			return Command{}, fmt.Errorf("missing required --q")
		}
		return c, nil
	case "q":
		c := Command{Action: "search", Color: "auto", QMode: true, Page: 1}
		if len(args) < 2 {
			return Command{}, fmt.Errorf("missing query")
		}
		rest := args[1:]
		filtered := make([]string, 0, len(rest))
		for _, token := range rest {
			lower := strings.ToLower(token)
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
			case "idx", "grep":
				if c.QBackend != "" && c.QBackend != strings.ToLower(token) {
					return Command{}, fmt.Errorf("cannot combine idx and grep filters")
				}
				c.QBackend = strings.ToLower(token)
				rest = rest[:len(rest)-1]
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
				lower := strings.ToLower(token)
				if strings.HasPrefix(lower, "p:") {
					raw := token[len("p:"):]
					page, err := strconv.Atoi(raw)
					if err != nil || page < 1 {
						return Command{}, fmt.Errorf("invalid p:%s", raw)
					}
					c.Page = page
					rest = rest[:len(rest)-1]
					continue
				}
				rest = rest[:]
				goto finalizeQuery
			}
		}
	finalizeQuery:
		if len(rest) > 0 {
			if _, err := strconv.Atoi(rest[len(rest)-1]); err == nil {
				return Command{}, fmt.Errorf("topk is fixed to 5 for q, use p:<n>")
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
	case "serve":
		c := Command{Action: "serve"}
		if len(args) == 2 && args[1] == "--stdio" {
			c.Stdio = true
			return c, nil
		}
		if len(args) == 1 {
			return Command{}, fmt.Errorf("missing serve mode")
		}
		return Command{}, fmt.Errorf("unknown flag %s", args[1])
	case "version":
		if len(args) > 1 {
			return Command{}, fmt.Errorf("unknown flag %s", args[1])
		}
		return Command{Action: "version"}, nil
	default:
		return Command{}, fmt.Errorf("unknown command %s", cmd)
	}
}
