package tag

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/internal/gitx"
	"orchard/ui/components"
)

func (v *View) menu(t tagEntry) giode.Element {
	return menuView(t, []components.MenuItem{
		{Icon: "copy", Label: "Copy name", Run: func() { v.env.Copy("Tag", t.Name) }},
		{Icon: "push", Label: "Push to origin", Run: func() {
			v.act(v.repo.ID, "Pushing "+t.Name, "Pushed "+t.Name, func(ctx context.Context, path string) error {
				return gitx.PushTag(ctx, path, "origin", t.Name)
			})
		}},
		{Icon: "pull", Label: "Fetch from origin", Run: func() {
			v.act(v.repo.ID, "Fetching tags", "Fetched tags from origin", func(ctx context.Context, path string) error {
				return gitx.FetchTags(ctx, path, "origin")
			})
		}},
		components.MenuSeparator,
		{Icon: "fetch", Label: "Recreate tag and release", Run: func() {
			v.recreate.Ask(v.env, v.confirm, v.repo, t.Name, "", func(core.Recreation, forge.Release) { v.load() })
		}},
		{Icon: "trash", Label: "Delete everywhere", Run: func() {
			v.sel.Clear()
			v.sel.Set(t.Name, true)
			v.confirmDelete(true)
		}},
	})
}

func (v *View) where(t tagEntry) giode.Element {
	switch {
	case t.Differs:
		return conflictingTag()
	case !t.Local:
		return remoteOnly()
	case !t.Remote:
		return localOnly()
	case !t.Annotated:
		return lightweightTag()
	}
	return noLocationBadge()
}

func (v *View) row(t tagEntry) giode.Element {
	return v.rowView(t, func() giode.Element {
		subject, age := t.Subject, components.Ago(t.When)
		if !t.Local {
			subject, age = "Fetch tags to bring it to this computer", ""
		} else if !t.Annotated && age != "" {
			age = "commit " + age
		}
		return v.tagRowContent(t, subject, age)
	})
}

// status says how the list compares with origin.
func (v *View) status() giode.Element {
	text := fmt.Sprintf("%d of %d", len(v.shown), len(v.tags))
	switch {
	case !v.hasOrigin():
		text += " · no origin to compare with"
	case v.checking:
		return checkingOrigin(text)
	case v.remoteErr != nil:
		return v.statusText(text)
	}
	return tagCounts(text)
}
