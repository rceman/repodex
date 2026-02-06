package mem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveContextNonGit(t *testing.T) {
	dir := t.TempDir()
	ctx, err := ResolveContext(dir)
	if err != nil {
		t.Fatalf("ResolveContext error: %v", err)
	}
	resolvedPath, err := filepath.EvalSymlinks(dir)
	if err != nil {
		resolvedPath = dir
	}
	if ctx.RepoRoot != resolvedPath {
		t.Fatalf("RepoRoot=%q, want %q", ctx.RepoRoot, resolvedPath)
	}
	if ctx.WorktreePath != resolvedPath {
		t.Fatalf("WorktreePath=%q, want %q", ctx.WorktreePath, resolvedPath)
	}
	if ctx.IsGit {
		t.Fatalf("expected non-git context")
	}
	if ctx.DefaultWriteScope != "project" {
		t.Fatalf("scope=%q, want project", ctx.DefaultWriteScope)
	}
	if ctx.ProjectID == "" || ctx.WorktreeID == "" {
		t.Fatalf("expected IDs to be set")
	}
}

func TestInitStoreCreatesDB(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))

	ctx, err := ResolveContext(dir)
	if err != nil {
		t.Fatalf("ResolveContext error: %v", err)
	}
	if err := InitStore(&ctx, "demo"); err != nil {
		t.Fatalf("InitStore error: %v", err)
	}
	info, err := os.Stat(ctx.DBPath)
	if err != nil {
		t.Fatalf("stat db path failed: %v", err)
	}
	if info.IsDir() {
		t.Fatalf("db path is directory: %s", ctx.DBPath)
	}
	if ctx.ProjectName != "demo" {
		t.Fatalf("ProjectName=%q, want demo", ctx.ProjectName)
	}
}
