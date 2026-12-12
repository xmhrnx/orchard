package pull

import (
	"context"
	"fmt"

	"orchard/internal/core"
	"orchard/internal/forge"
)

func prKey(n int) string { return fmt.Sprint(n) }

func (v *View) keys() []string {
	keys := make([]string, len(v.pulls))
	for i, p := range v.pulls {
		keys[i] = prKey(p.Number)
	}
	return keys
}

// Open loads the open requests of a repository.
func (v *View) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.sel.Clear()
		v.pulls, v.loadErr = nil, nil
		v.confirm.Close()
	}
	v.repo = r
	v.account, v.slug, v.linked = v.env.WS.HostedRepo(r)
	v.load()
}

func (v *View) load() {
	tag := v.gen.Next()
	if !v.linked {
		v.loading = false
		return
	}
	v.fresh.Mark(v.repo)
	acc, slug := v.account, v.slug
	v.loading = true
	core.Query(v.env.WS, func(ctx context.Context) ([]forge.PullRequest, error) {
		client, err := v.env.WS.Client(acc)
		if err != nil {
			return nil, err
		}
		return client.PullRequests(ctx, slug)
	}, func(list []forge.PullRequest, err error) {
		if !v.gen.Current(tag) {
			return
		}
		// A failed load keeps the last list and says so inline: it
		// retries every minute, and a toast each time would nag.
		v.loading, v.loadErr = false, err
		if err != nil {
			return
		}
		v.pulls = list
		v.sel.Retain(v.keys())
	})
}
