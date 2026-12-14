package branch

import (
	"context"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/theme"
)

func (v *View) row(b gitx.Branch) giode.Element {
	return v.rowView(b, func() giode.Element {
		icon, tint := "branch", theme.Primary
		if b.Remote {
			icon, tint = "globe", theme.Info
		}
		nameStyle := theme.Ellipsis(theme.Tinted(theme.Code, theme.Text))
		nameStyle.MaxWidth = 300

		return v.branchRowContent(b, icon, tint, nameStyle)
	})
}

// upstreamLabel names a branch's upstream briefly: just the remote when
// the branch tracks its namesake there ("origin" for origin/main).
func upstreamLabel(b gitx.Branch) string {
	if remote, ref, ok := strings.Cut(b.Upstream, "/"); ok && ref == b.Name {
		return remote
	}
	return b.Upstream
}

func (v *View) menu(b gitx.Branch) giode.Element {
	return menuView(b, []components.MenuItem{components.MenuItem{Icon: "check", Label: "Check out", Run: func() {
		v.act(v.repo.ID, "Switching", "Switched to "+b.Name, func(ctx context.Context, path string) error { return gitx.Checkout(ctx, path, b) })
	}}, components.MenuItem{Icon: "merge", Label: "Merge into current branch", Run: func() {
		v.act(v.repo.ID, "Merging", "Merged "+b.Name, func(ctx context.Context, path string) error { return gitx.Merge(ctx, path, b.Name, false) })
	}}, components.MenuItem{Icon: "branch", Label: "Rebase current branch onto this", Run: func() {
		v.act(v.repo.ID, "Rebasing", "Rebased onto "+b.Name, func(ctx context.Context, path string) error { return gitx.Rebase(ctx, path, b.Name) })
	}}, components.MenuSeparator, components.MenuItem{Icon: "settings", Label: "Rename…", Run: func() { v.rename(b) }}, components.MenuItem{Icon: "copy", Label: "Copy name", Run: func() { v.env.Copy("Branch name", b.Name) }}})
}
