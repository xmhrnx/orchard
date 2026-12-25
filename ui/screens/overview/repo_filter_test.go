package overview

import (
	"errors"
	"testing"

	"orchard/internal/core"
	"orchard/internal/gitx"
)

func TestFiltersIncludeTheRightRepositories(t *testing.T) {
	up := gitx.Status{Upstream: "origin/main"}
	ahead, behind := up, up
	ahead.Ahead, behind.Behind = 1, 1
	for name, c := range map[string]struct {
		repo core.RepoState
		in   []repoFilter
	}{
		"clean":       {core.RepoState{Loaded: true, Status: up}, []repoFilter{filterClean}},
		"ahead":       {core.RepoState{Loaded: true, Status: ahead}, []repoFilter{filterAhead}},
		"behind":      {core.RepoState{Loaded: true, Status: behind}, []repoFilter{filterBehind}},
		"no upstream": {core.RepoState{Loaded: true}, []repoFilter{filterIssues}},
		"broken":      {core.RepoState{Loaded: true, Err: errors.New("gone")}, []repoFilter{filterIssues}},
		"not read":    {core.RepoState{}, nil},
	} {
		want := map[repoFilter]bool{filterAll: true}
		for _, f := range c.in {
			want[f] = true
		}
		for f := filterAll; f <= filterIssues; f++ {
			if got := f.includes(&c.repo); got != want[f] {
				t.Errorf("%s: filter %d includes it = %v", name, f, got)
			}
		}
	}
}

func TestMatchesQuery(t *testing.T) {
	r := &core.RepoState{Status: gitx.Status{Branch: "Feature/login"}}
	r.Name, r.Group = "Atlas", "Work"
	for q, want := range map[string]bool{"": true, "atl": true, "login": true, "work": true, "zzz": false} {
		if matchesQuery(r, q) != want {
			t.Errorf("query %q: got %v", q, !want)
		}
	}
}
