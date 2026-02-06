package app

import (
	"fmt"
	"os"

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
