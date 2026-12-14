package remote

import (
	"context"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/internal/gitx"
	"orchard/ui/components"
)

func (v *View) rows() giode.Element {
	rows := make([]giode.Element, len(v.remotes))
	for i, r := range v.remotes {
		rows[i] = v.row(r)
	}
	return remoteListRowsView(rows)
}

// webURL turns a remote into the repository's web page, when it is on
// a recognisable host.
func webURL(remote string) string {
	loc, ok := forge.ParseRemote(remote)
	if !ok {
		return ""
	}
	return "https://" + loc.Host + "/" + loc.Repo
}

func (v *View) row(r gitx.Remote) giode.Element {

	return rowView(r, []components.MenuItem{components.MenuItem{Icon: "external", Label: "Open in browser", Run: func() {
		if u := webURL(r.FetchURL); u != "" {
			v.env.OpenURL(u)
		}
	}}, components.MenuItem{Icon: "copy", Label: "Copy URL", Run: func() { v.env.Copy("URL", r.FetchURL) }}, components.MenuItem{Icon: "link", Label: "Change URL…", Run: func() {
		id := v.repo.ID
		v.prompt.Ask("Change "+r.Name+" URL", "URL", "", r.FetchURL, "Save", func(url string) {
			v.act(id, "Updating remote", "Remote updated", func(ctx context.Context, path string) error {
				return gitx.SetRemoteURL(ctx, path, r.Name, strings.TrimSpace(url))
			})
		})
	}}, components.MenuSeparator, components.MenuItem{Icon: "trash", Label: "Remove", Run: func() {
		id := v.repo.ID
		v.confirm.Ask("Remove "+r.Name+"?", "The remote and its tracking branches are removed from this repository. Nothing changes on the server.", "Remove", true, func() {
			v.act(id, "Removing remote", "Removed "+r.Name, func(ctx context.Context, path string) error { return gitx.RemoveRemote(ctx, path, r.Name) })
		})
	}}})
}
