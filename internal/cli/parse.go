// Package cli parses repodex command-line arguments into structured commands.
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
	SymbolPath        string
	SymbolLine        int
	WordsOnly         bool
	GrepOnly          bool
	MatchCase         bool
	ExtFilter         string
	ExtFilterProvided bool
	Page              int
	Range             string
	QPath             string
	QSections         bool
	FilesGlob         string
	FilesExt          string
	FilesExtProvided  bool
	FilesTree         bool
	FilesFull         bool
	FilesLines        bool
	Timing            bool
	MapMode           string
	MapPath           string
	MapDiffFull       bool
	StructureFormat   string
	MemName           string
	MemLogsLimit      int
	MemLogsSince      string
	MemLogsContains   string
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
	case "update":
		if len(args) > 1 {
			return Command{}, fmt.Errorf("unknown flag %s", args[1])
		}
		return Command{Action: "update"}, nil
	case "scan":
		if len(args) > 1 {
			return Command{}, fmt.Errorf("unknown flag %s", args[1])
		}
		return Command{Action: "sync"}, nil
	case "q":
		return parseSearchArgs(args, false)
	case "search":
		return parseSearchArgs(args, false)
	case "grep":
		return parseSearchArgs(args, true)
	case "list":
		if len(args) != 2 {
			return Command{}, fmt.Errorf("usage: repodex list <path>")
		}
		return Command{Action: "list", Path: args[1]}, nil
	case "etag":
		if len(args) != 3 {
			return Command{}, fmt.Errorf("usage: repodex etag <path> <line_or_range>")
		}
		return Command{Action: "etag", Path: args[1], Range: args[2]}, nil
	case "hash":
		if len(args) != 2 {
			return Command{}, fmt.Errorf("usage: repodex hash <path>")
		}
		return Command{Action: "hash", Path: args[1]}, nil
	case "map":
		parsed := Command{Action: "map"}
		for i := 1; i < len(args); i++ {
			token := args[i]
			lower := strings.ToLower(token)
			switch {
			case lower == "snapshot":
				if parsed.MapMode != "" {
					return Command{}, fmt.Errorf("usage: repodex map [snapshot [sync]] [--full] [format:original|format:compact] [<path>]")
				}
				parsed.MapMode = "snapshot"
			case lower == "sync":
				if parsed.MapMode != "snapshot" {
					return Command{}, fmt.Errorf("usage: repodex map [snapshot [sync]] [--full] [format:original|format:compact] [<path>]")
				}
				parsed.MapMode = "snapshot_sync"
			case lower == "--full":
				parsed.MapDiffFull = true
			case strings.HasPrefix(lower, "format:"):
				format := strings.TrimSpace(lower[len("format:"):])
				if format == "" {
					return Command{}, fmt.Errorf("invalid format:%s", format)
				}
				switch format {
				case "original", "compact":
					parsed.StructureFormat = format
				default:
					return Command{}, fmt.Errorf("invalid format:%s", format)
				}
			default:
				if parsed.MapPath != "" {
					return Command{}, fmt.Errorf("usage: repodex map [snapshot [sync]] [--full] [format:original|format:compact] [<path>]")
				}
				parsed.MapPath = token
			}
		}
		if parsed.MapDiffFull && parsed.MapMode != "snapshot_sync" {
			return Command{}, fmt.Errorf("usage: repodex map snapshot sync [--full] [format:original|format:compact] [<path>]")
		}
		return parsed, nil
	case "files":
		c := Command{Action: "files", FilesTree: true}
		sawTree := false
		sawFull := false
		i := 1
		for i < len(args) {
			arg := args[i]
			lower := strings.ToLower(arg)
			if strings.HasPrefix(lower, "ext:") {
				c.FilesExt = arg[len("ext:"):]
				c.FilesExtProvided = true
				i++
				continue
			}
			if lower == "--lines" {
				c.FilesLines = true
				i++
				continue
			}
			if lower == "--full" {
				if sawFull || sawTree {
					return Command{}, fmt.Errorf("unexpected argument %s", arg)
				}
				c.FilesFull = true
				c.FilesTree = false
				sawFull = true
				i++
				continue
			}
			if lower == "--tree" {
				if sawFull {
					return Command{}, fmt.Errorf("unexpected argument %s", arg)
				}
				c.FilesTree = true
				sawTree = true
				i++
				continue
			}
			if c.FilesGlob != "" {
				return Command{}, fmt.Errorf("unexpected argument %s", arg)
			}
			c.FilesGlob = arg
			i++
		}
		return c, nil
	case "tokens":
		c := Command{Action: "tokens"}
		for _, arg := range args[1:] {
			if arg == "--time" {
				c.Timing = true
				continue
			}
			if c.Path != "" {
				return Command{}, fmt.Errorf("usage: repodex tokens [path] [--time]")
			}
			if strings.HasPrefix(arg, "-") {
				return Command{}, fmt.Errorf("unknown flag %s", arg)
			}
			c.Path = arg
		}
		return c, nil
	case "rules":
		if len(args) > 1 {
			return Command{}, fmt.Errorf("unknown flag %s", args[1])
		}
		return Command{Action: "rules"}, nil
	case "symbol":
		if len(args) != 3 {
			return Command{}, fmt.Errorf("usage: repodex symbol <path> <line>")
		}
		line, err := strconv.Atoi(args[2])
		if err != nil || line < 1 {
			return Command{}, fmt.Errorf("invalid line %s", args[2])
		}
		return Command{Action: "symbol", SymbolPath: args[1], SymbolLine: line}, nil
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
	case "mem":
		if len(args) < 2 {
			return Command{}, fmt.Errorf("missing mem subcommand")
		}
		sub := strings.ToLower(strings.TrimSpace(args[1]))
		switch sub {
		case "init":
			parsed := Command{Action: "mem", Subcommand: "init"}
			for i := 2; i < len(args); i++ {
				if args[i] != "--name" {
					return Command{}, fmt.Errorf("unknown flag %s", args[i])
				}
				if parsed.MemName != "" {
					return Command{}, fmt.Errorf("unknown flag %s", args[i])
				}
				if i+1 >= len(args) {
					return Command{}, fmt.Errorf("usage: repodex mem init [--name <name>]")
				}
				name := strings.TrimSpace(args[i+1])
				if name == "" {
					return Command{}, fmt.Errorf("usage: repodex mem init [--name <name>]")
				}
				parsed.MemName = name
				i++
			}
			return parsed, nil
		case "whoami":
			if len(args) > 2 {
				return Command{}, fmt.Errorf("usage: repodex mem whoami")
			}
			return Command{Action: "mem", Subcommand: "whoami"}, nil
		case "path":
			if len(args) > 2 {
				return Command{}, fmt.Errorf("usage: repodex mem path")
			}
			return Command{Action: "mem", Subcommand: "path"}, nil
		case "logs":
			parsed := Command{
				Action:       "mem",
				Subcommand:   "logs",
				MemLogsLimit: 50,
			}
			for i := 2; i < len(args); i++ {
				switch args[i] {
				case "--limit":
					if i+1 >= len(args) {
						return Command{}, fmt.Errorf("usage: repodex mem logs [--limit N] [--since <RFC3339>] [--contains <text>]")
					}
					n, convErr := strconv.Atoi(args[i+1])
					if convErr != nil || n <= 0 {
						return Command{}, fmt.Errorf("invalid --limit %s", args[i+1])
					}
					parsed.MemLogsLimit = n
					i++
				case "--since":
					if i+1 >= len(args) {
						return Command{}, fmt.Errorf("usage: repodex mem logs [--limit N] [--since <RFC3339>] [--contains <text>]")
					}
					parsed.MemLogsSince = strings.TrimSpace(args[i+1])
					if parsed.MemLogsSince == "" {
						return Command{}, fmt.Errorf("usage: repodex mem logs [--limit N] [--since <RFC3339>] [--contains <text>]")
					}
					i++
				case "--contains":
					if i+1 >= len(args) {
						return Command{}, fmt.Errorf("usage: repodex mem logs [--limit N] [--since <RFC3339>] [--contains <text>]")
					}
					parsed.MemLogsContains = args[i+1]
					i++
				default:
					return Command{}, fmt.Errorf("unknown flag %s", args[i])
				}
			}
			return parsed, nil
		default:
			return Command{}, fmt.Errorf("unknown mem subcommand %s", args[1])
		}
	default:
		return Command{}, fmt.Errorf("unknown command %s", cmd)
	}
}

func parseSearchArgs(args []string, grepOnly bool) (Command, error) {
	c := Command{Action: "search", GrepOnly: grepOnly}
	if len(args) < 2 {
		return Command{}, fmt.Errorf("missing query")
	}
	c.Q = args[1]
	if c.Q == "" {
		return Command{}, fmt.Errorf("missing query")
	}
	pageSet := false
	for _, token := range args[2:] {
		lower := strings.ToLower(token)
		switch {
		case strings.HasPrefix(lower, "page:") || strings.HasPrefix(lower, "p:"):
			raw := token
			if strings.HasPrefix(lower, "page:") {
				raw = token[len("page:"):]
			} else {
				raw = token[len("p:"):]
			}
			page, err := strconv.Atoi(raw)
			if err != nil || page < 1 {
				return Command{}, fmt.Errorf("invalid page:%s", raw)
			}
			if pageSet {
				return Command{}, fmt.Errorf("duplicate page argument page:%d", page)
			}
			c.Page = page
			pageSet = true
		case strings.HasPrefix(lower, "ext:"):
			c.ExtFilter = token[len("ext:"):]
			c.ExtFilterProvided = true
		case lower == "--exact":
			c.WordsOnly = true
		case lower == "--case":
			c.MatchCase = true
		case lower == "sections":
			c.QSections = true
		default:
			if strings.HasPrefix(lower, "in:") {
				return Command{}, fmt.Errorf("unexpected argument %s", token)
			}
			if c.QPath != "" {
				return Command{}, fmt.Errorf("unexpected argument %s", token)
			}
			c.QPath = token
		}
	}
	if c.Q == "" {
		return Command{}, fmt.Errorf("missing query")
	}
	return c, nil
}
