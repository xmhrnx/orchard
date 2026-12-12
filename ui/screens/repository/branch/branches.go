package branch

import (
	"context"
	"strings"

	"orchard/internal/core"
	"orchard/internal/gitx"
)

func branchKey(b gitx.Branch) string {
	if b.Remote {
		return "remote:" + b.Name
	}
	return "local:" + b.Name
}

// Open loads a repository's branches.
func (v *View) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.sel.Clear()
		v.branches = nil
		v.prompt.Close()
		v.confirm.Close()
	}
	v.repo = r
	v.load()
}

func (v *View) load() {
	tag := v.gen.Next()
	path := v.repo.Path
	v.revision = v.repo.Revision
	core.Query(v.env.WS, func(ctx context.Context) ([]gitx.Branch, error) {
		return gitx.Branches(ctx, path)
	}, func(list []gitx.Branch, err error) {
		if !v.gen.Current(tag) {
			return
		}
		v.env.Fail("Loading branches", err)
		v.branches = list
		keys := make([]string, len(list))
		for i, b := range list {
			keys[i] = branchKey(b)
		}
		v.sel.Retain(keys)
	})
}

func (v *View) filter() {
	q := strings.ToLower(v.search.Query())
	scope := v.scope.Selected()
	v.shown = v.shown[:0]
	for _, b := range v.branches {
		if (scope == 0 && b.Remote) || (scope == 1 && !b.Remote) {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(b.Name), q) {
			v.shown = append(v.shown, b)
		}
	}
}
