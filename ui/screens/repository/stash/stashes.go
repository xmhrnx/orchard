package stash

import (
	"context"

	"orchard/internal/core"
	"orchard/internal/gitx"
)

// Open loads a repository's stashes.
func (v *View) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.stashes = nil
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
	core.Query(v.env.WS, func(ctx context.Context) ([]gitx.Stash, error) {
		return gitx.Stashes(ctx, path)
	}, func(list []gitx.Stash, err error) {
		if !v.gen.Current(tag) {
			return
		}
		v.env.Fail("Loading stashes", err)
		v.stashes = list
	})
}

// act runs a git action in repository id and reloads the stashes.
func (v *View) act(id, busy, success string, fn func(ctx context.Context, path string) error) {
	v.env.WS.Do(id, busy, fn, func(err error) {
		v.env.Done(success, err)
		v.load()
	})
}

func (v *View) stash() {
	id := v.repo.ID
	v.prompt.Ask("Stash changes", "A note to recognise it later (optional words help)", "half-done refactor", "WIP", "Stash", func(msg string) {
		v.act(id, "Stashing", "Changes stashed", func(ctx context.Context, path string) error { return gitx.SaveStash(ctx, path, msg) })
	})
}
