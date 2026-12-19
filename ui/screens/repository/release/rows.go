package release

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/theme"
)

func (v *View) body() giode.Element {
	switch {
	case !v.linked:
		host := "this repository's host"
		if loc, ok := forge.ParseRemote(v.repo.Origin); ok {
			host = loc.Host
		}
		return v.emptyState(host)
	case !v.supported:
		return v.noReleasesHere()
	case v.loadErr != nil:
		return v.failedToLoadReleases()
	case v.loading && len(v.data.releases) == 0:
		return loadingReleases()
	case len(v.data.releases) == 0:
		return v.noReleasesYet()
	case len(v.shown) == 0:
		return noMatches()
	}
	return v.bodyView()
}

func (v *View) row(r forge.Release) giode.Element {
	id := r.ID
	recreate := giode.Keyed("release-recreate", id, func() *components.IconAction {
		return recreateReleaseAction(func() {
			for _, rel := range v.data.releases {
				if rel.ID == id {
					v.recreateRelease(rel)
					return
				}
			}
		})
	})
	show := giode.Keyed("release-open", r.ID, func() *components.IconAction {
		return showRelease(func() {
			for _, rel := range v.data.releases {
				if rel.ID == id {
					v.opened = id
					v.panel.Show(rel)
				}
			}
		})
	})
	return v.rowView(r, func() giode.Element {
		meta := []string{}
		if r.Author != "" {
			meta = append(meta, r.Author)
		}
		if n := len(r.Assets); n > 0 {
			meta = append(meta, components.Plural(n, "asset", "assets"))
			if d := r.Downloads(); d > 0 {
				meta = append(meta, components.Plural(d, "download", "downloads"))
			}
		}
		when := r.Published
		if when.IsZero() {
			when = r.Created
		}
		meta = append(meta, components.Ago(when))
		bg := giode.Color("transparent")
		if v.opened == r.ID {
			bg = theme.Hover
		}
		return releaseRowContent(bg, r, meta, recreate, show)
	})
}
