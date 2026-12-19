package ui

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/components"
	"orchard/ui/env"
)

func (r *Root) discoverAccounts() {
	if r.discovering {
		return
	}
	r.discovering = true
	r.env.WS.DiscoverAccounts(func(n int, err error) {
		r.discovering = false
		r.env.Fail("Saving CLI accounts", err)
		if n == 0 {
			return
		}
		r.env.Toasts.Show(giode.ToastSuccess, "Connected "+components.Plural(n, "CLI account", "CLI accounts"))
		route := r.env.Nav.Current()
		switch route.Page {
		case env.PageRepo:
			r.repo.Open(route.RepoID)
		case env.PageClone:
			r.clone.Open()
		}
	})
}
