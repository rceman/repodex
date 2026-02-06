package app

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/memkit/repodex/internal/mem"
)

func runMemInit(nameOverride string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	ctx, err := mem.ResolveContext(cwd)
	if err != nil {
		return err
	}
	if err := mem.InitStore(&ctx, nameOverride); err != nil {
		return err
	}

	_, _ = fmt.Fprintln(os.Stdout, "MEM INIT OK")
	_, _ = fmt.Fprintf(os.Stdout, "project: %s (id=%s)\n", ctx.ProjectName, ctx.ProjectID)
	_, _ = fmt.Fprintf(os.Stdout, "root: %s\n", ctx.RepoRoot)
	_, _ = fmt.Fprintf(os.Stdout, "remote: %s\n", ctx.CanonicalRemote)
	_, _ = fmt.Fprintf(os.Stdout, "default_branch: %s\n", ctx.DefaultBranch)
	_, _ = fmt.Fprintf(os.Stdout, "current_branch: %s\n", ctx.CurrentBranch)
	_, _ = fmt.Fprintf(os.Stdout, "branch_key: %s\n", ctx.BranchKey)
	_, _ = fmt.Fprintf(os.Stdout, "scope_default: %s\n", ctx.DefaultWriteScope)
	_, _ = fmt.Fprintf(os.Stdout, "db: %s\n", ctx.DBPath)
	return nil
}

func runMemWhoami() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	ctx, err := mem.ResolveContext(cwd)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(os.Stdout, "MEM WHOAMI")
	_, _ = fmt.Fprintf(os.Stdout, "project: %s (id=%s)\n", ctx.ProjectName, ctx.ProjectID)
	_, _ = fmt.Fprintf(os.Stdout, "root: %s\n", ctx.RepoRoot)
	_, _ = fmt.Fprintf(os.Stdout, "worktree: %s\n", ctx.WorktreePath)
	_, _ = fmt.Fprintf(os.Stdout, "remote: %s\n", ctx.CanonicalRemote)
	_, _ = fmt.Fprintf(os.Stdout, "default_branch: %s\n", ctx.DefaultBranch)
	_, _ = fmt.Fprintf(os.Stdout, "current_branch: %s\n", ctx.CurrentBranch)
	_, _ = fmt.Fprintf(os.Stdout, "branch_key: %s\n", ctx.BranchKey)
	_, _ = fmt.Fprintf(os.Stdout, "detached: %t\n", ctx.IsDetached)
	_, _ = fmt.Fprintf(os.Stdout, "scope_default: %s\n", ctx.DefaultWriteScope)
	_, _ = fmt.Fprintf(os.Stdout, "db: %s\n", ctx.DBPath)
	return nil
}

func runMemPath() error {
	path, err := mem.DBPath()
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(os.Stdout, path)
	return nil
}

func runMemLogs(limit int, since string, contains string) error {
	if trimmed := strings.TrimSpace(since); trimmed != "" {
		if _, err := time.Parse(time.RFC3339, trimmed); err != nil {
			return fmt.Errorf("invalid --since %q (expected RFC3339)", since)
		}
	}
	path, err := mem.DBPath()
	if err != nil {
		return err
	}
	rows, err := mem.ListCommandLogs(path, mem.CommandLogFilter{
		Limit:    limit,
		SinceUTC: since,
		Contains: contains,
	})
	if err != nil {
		return err
	}
	for _, row := range rows {
		cmdText := "repodex"
		if trimmed := strings.TrimSpace(row.CmdText); trimmed != "" {
			cmdText += " " + trimmed
		}
		project := "null"
		if row.ProjectID.Valid {
			project = strconv.FormatInt(row.ProjectID.Int64, 10)
		}
		worktree := "null"
		if row.WorktreeID.Valid {
			worktree = strconv.FormatInt(row.WorktreeID.Int64, 10)
		}
		_, _ = fmt.Fprintf(
			os.Stdout,
			"%s cmd=%q exit=%d ms=%d project=%s worktree_ref=%s\n",
			row.TSUTC,
			cmdText,
			row.ExitCode,
			row.DurationMS,
			project,
			worktree,
		)
	}
	return nil
}
