package release

import (
	"slices"

	"orchard/internal/core"
	"orchard/internal/forge"
)

func (v *View) recreateRelease(r forge.Release) {
	v.recreate.Ask(v.env, v.confirm, v.repo, r.Tag, r.ID, v.recreated)
}

func (v *View) recreated(p core.Recreation, r forge.Release) {
	if v.account.ID != p.Account.ID || v.slug != p.Slug {
		return
	}
	if r.ID == "" {
		v.load()
		return
	}
	old := p.Release.ID
	v.sel.Set(old, false)
	v.data.releases = slices.DeleteFunc(v.data.releases, func(item forge.Release) bool { return item.ID == old })
	v.created(p.Account, p.Slug, r)
	if v.opened == old {
		v.opened = r.ID
		v.panel.Show(r)
	}
}
