package stash

import (
	"context"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
	"orchard/ui/components"
)

func (v *View) rows() giode.Element {
	rows := make([]giode.Element, len(v.stashes))
	for i, s := range v.stashes {
		rows[i] = v.row(s)
	}
	return stashListRowsView(rows)
}

func (v *View) row(s gitx.Stash) giode.Element {
	return rowView(s, []components.MenuItem{components.MenuItem{Icon: "undo", Label: "Apply and drop (pop)", Run: func() {
		v.act(v.repo.ID, "Restoring", "Stash restored", func(ctx context.Context, path string) error { return gitx.ApplyStash(ctx, path, s.Index, true) })
	}}, components.MenuItem{Icon: "copy", Label: "Apply and keep", Run: func() {
		v.act(v.repo.ID, "Applying", "Stash applied", func(ctx context.Context, path string) error { return gitx.ApplyStash(ctx, path, s.Index, false) })
	}}, components.MenuSeparator, components.MenuItem{Icon: "trash", Label: "Drop", Run: func() {
		id := v.repo.ID
		v.confirm.Ask("Drop this stash?", "\""+s.Message+"\" will be deleted.", "Drop", true, func() {
			v.act(id, "Dropping", "Stash dropped", func(ctx context.Context, path string) error { return gitx.DropStash(ctx, path, s.Index) })
		})
	}}})
}
