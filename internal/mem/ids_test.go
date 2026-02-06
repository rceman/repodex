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
