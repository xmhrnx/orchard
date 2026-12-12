package remote

import (
	"context"

	"orchard/internal/core"
	"orchard/internal/gitx"
)

// Open loads a repository's remotes.
func (v *View) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.remotes = nil
		v.prompt.Close()
		v.confirm.Close()
	}
	v.repo = r
	v.load()
}

func (v *View) load() {
	tag := v.gen.Next()
	v.fresh.Mark(v.repo)
	path := v.repo.Path
	core.Query(v.env.WS, func(ctx context.Context) ([]gitx.Remote, error) {
		return gitx.Remotes(ctx, path)
	}, func(list []gitx.Remote, err error) {
		if !v.gen.Current(tag) {
			return
		}
		v.env.Fail("Loading remotes", err)
		v.remotes = list
	})
}

// act runs a git action in repository id and reloads the remotes.
func (v *View) act(id, busy, success string, fn func(ctx context.Context, path string) error) {
	v.env.WS.Do(id, busy, fn, func(err error) {
		v.env.Done(success, err)
		v.load()
	})
}

func (v *View) addRemote() {
	id := v.repo.ID
	v.prompt.Ask("Add remote", "Name", "upstream", "upstream", "Next", func(name string) {
		v.prompt.Ask("Add remote "+name, "URL", "git@host:owner/repo.git", "", "Add", func(url string) {
			v.act(id, "Adding remote", "Added "+name, func(ctx context.Context, path string) error { return gitx.AddRemote(ctx, path, name, url) })
		})
	})
}
