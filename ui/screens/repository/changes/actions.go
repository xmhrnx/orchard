package changes

import (
	"context"
	"fmt"

	"orchard/internal/gitx"
)

// after reports how an index change went. The open diff follows on its
// own: the change refreshes the status, and resync then reloads the
// diff or closes it if the file moved or is no longer changed.
func (v *View) after(what string) func(error) {
	return func(err error) { v.env.Fail(what, err) }
}

func (v *View) stage(paths []string) {
	v.env.WS.Do(v.repoID, "Staging", func(ctx context.Context, path string) error {
		return gitx.Stage(ctx, path, paths...)
	}, v.after("Staging"))
}

func (v *View) unstage(paths []string) {
	v.env.WS.Do(v.repoID, "Unstaging", func(ctx context.Context, path string) error {
		return gitx.Unstage(ctx, path, paths...)
	}, v.after("Unstaging"))
}

// discard throws away changes in repository id.
func (v *View) discard(id string, tracked, untracked []string) {
	v.env.WS.Do(id, "Discarding", func(ctx context.Context, path string) error {
		return gitx.Discard(ctx, path, tracked, untracked)
	}, v.after("Discarding"))
}

func (v *View) confirmDiscardOne() {
	c, id := v.selected.change, v.repoID
	v.confirm.Ask("Discard changes to "+c.Path+"?", "Your edits to this file will be lost. This can't be undone.", "Discard", true, func() {
		if c.Kind == gitx.Untracked {
			v.discard(id, nil, []string{c.Path})
		} else {
			v.discard(id, []string{c.Path}, nil)
		}
	})
}

func (v *View) confirmDiscardAll() {
	st := v.repo().Status
	var tracked, untracked []string
	for _, c := range st.Unstaged {
		tracked = append(tracked, c.Path)
	}
	for _, c := range st.Untracked {
		untracked = append(untracked, c.Path)
	}
	body := fmt.Sprintf("%d modified and %d new files will be reset. Staged changes are kept. This can't be undone.", len(tracked), len(untracked))
	id := v.repoID
	v.confirm.Ask("Discard all unstaged changes?", body, "Discard all", true, func() { v.discard(id, tracked, untracked) })
}
