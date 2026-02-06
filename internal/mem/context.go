// Package mem manages global memory context and persistence metadata.
package mem

// Context describes resolved repository/worktree identity and mem DB path.
type Context struct {
	RepoRoot          string
	WorktreePath      string
	ProjectID         string
	ProjectName       string
	CanonicalRemote   string
	DefaultBranch     string
	CurrentBranch     string
	BranchKey         string
	IsDetached        bool
	IsGit             bool
	DBPath            string
	DefaultWriteScope string
	WorktreeID        string
	BranchID          string
}

// ResolveContext returns canonical mem context for the provided working directory.
func ResolveContext(cwd string) (Context, error) {
	dbPath, err := DBPath()
	if err != nil {
		return Context{}, err
	}

	gitCtx, err := detectGitContext(cwd)
	if err != nil {
		return Context{}, err
	}

	ctx := Context{
		RepoRoot:        gitCtx.RepoRoot,
		WorktreePath:    gitCtx.WorktreePath,
		CanonicalRemote: gitCtx.CanonicalRemote,
		DefaultBranch:   gitCtx.DefaultBranch,
		CurrentBranch:   gitCtx.CurrentBranch,
		BranchKey:       gitCtx.BranchKey,
		IsDetached:      gitCtx.IsDetached,
		IsGit:           gitCtx.IsGit,
		DBPath:          dbPath,
	}
	ctx.ProjectName = deriveProjectName(ctx.CanonicalRemote, ctx.WorktreePath)
	ctx.ProjectID = ctx.CanonicalRemote
	if ctx.ProjectID == "" {
		ctx.ProjectID = ctx.WorktreePath
	}
	ctx.WorktreeID = ctx.WorktreePath
	if ctx.BranchKey != "" {
		ctx.BranchID = ctx.BranchKey
	}
	if ctx.CurrentBranch != "" && !ctx.IsDetached {
		ctx.DefaultWriteScope = "branch"
	} else {
		ctx.DefaultWriteScope = "project"
	}
	return ctx, nil
}
