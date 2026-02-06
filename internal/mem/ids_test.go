package mem

import "testing"

func TestNormalizeRemoteURL(t *testing.T) {
	cases := map[string]string{
		"git@github.com:you/repo.git":         "github.com/you/repo",
		"https://github.com/you/repo.git":     "github.com/you/repo",
		"ssh://git@github.com/you/repo.git":   "github.com/you/repo",
		"https://github.com/you/repo/":        "github.com/you/repo",
		"gitlab.com:team/project.git":         "gitlab.com/team/project",
		"  https://GitHub.com/You/Repo.git  ": "github.com/You/Repo",
		"":                                    "",
	}
	for in, want := range cases {
		got := normalizeRemoteURL(in)
		if got != want {
			t.Fatalf("normalizeRemoteURL(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestIDDeterminism(t *testing.T) {
	p1 := projectID("github.com/memkit/repodex", "/tmp/x")
	p2 := projectID("github.com/memkit/repodex", "/tmp/y")
	if p1 != p2 {
		t.Fatalf("project IDs should match when canonical remote matches: %q != %q", p1, p2)
	}
	wt1 := worktreeID(p1, "/tmp/x")
	wt2 := worktreeID(p1, "/tmp/x")
	if wt1 != wt2 {
		t.Fatalf("worktree IDs should be deterministic: %q != %q", wt1, wt2)
	}
	br1 := branchID(wt1, "feature/mem")
	br2 := branchID(wt1, "feature/mem")
	if br1 != br2 {
		t.Fatalf("branch IDs should be deterministic: %q != %q", br1, br2)
	}
}
