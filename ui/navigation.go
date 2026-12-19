package ui

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/store"
	"orchard/ui/env"
	"orchard/ui/theme"
)

func (r *Root) navigated(to env.Route) {
	r.env.WS.SetActiveRepo(to.RepoID)
	switch to.Page {
	case env.PageAccounts:
		r.discoverAccounts()
	case env.PageRepo:
		r.repo.Open(to.RepoID)
	case env.PageClone:
		r.clone.Open()
	}
}

func (r *Root) openPalette() { r.palette.Open() }

func (r *Root) toggleTheme() { r.applyTheme(!theme.IsDark()) }

// applyTheme switches the palette and remembers the choice.
func (r *Root) applyTheme(dark bool) {
	theme.SetDark(dark)
	name := "light"
	if dark {
		name = "dark"
	}
	r.env.Fail("Saving settings", r.env.WS.UpdateSettings(func(s *store.Settings) { s.Theme = name }))
}

func (r *Root) page() giode.Element {
	switch r.env.Nav.Current().Page {
	case env.PageRepo:
		return r.repo
	case env.PageClone:
		return r.clone
	case env.PageAccounts:
		return r.accounts
	case env.PageSettings:
		return r.settings
	}
	return r.repos
}

func (r *Root) title() string {
	switch r.env.Nav.Current().Page {
	case env.PageRepo:
		if repo := r.env.WS.Repo(r.env.Nav.Current().RepoID); repo != nil {
			return repo.Name
		}
	case env.PageClone:
		return "Clone"
	case env.PageAccounts:
		return "Accounts"
	case env.PageSettings:
		return "Settings"
	}
	return "Orchard"
}
