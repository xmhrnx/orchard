package shell

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/internal/core"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// Sidebar is the left rail: the brand, the main destinations, pinned
// repositories and a live activity footer.
type Sidebar struct {
	env       *env.Env
	nav       []*components.NavItem
	scroll    *scroll.Scroll
	search    *giode.PressableElement
	themeMode *components.IconAction
	coffer    func() giode.Element
}

// NewSidebar creates the sidebar; openPalette opens the command palette
// and toggleTheme switches light and dark. Create it once.
func NewSidebar(e *env.Env, openPalette, toggleTheme func(), coffer func() giode.Element) *Sidebar {
	s := &Sidebar{env: e, coffer: coffer}
	s.bindControls(openPalette, toggleTheme)
	page := func(p env.Page) func() bool {
		return func() bool { return e.Nav.Current().Page == p }
	}
	s.nav = []*components.NavItem{
		sidebarRepositories(page, func() int { return len(e.WS.Repos()) }, func() { e.Nav.Open(env.PageRepos) }),
		sidebarClone(page, func() { e.Nav.Open(env.PageClone) }),
		sidebarAccounts(page, func() int { return len(e.WS.Accounts()) }, func() { e.Nav.Open(env.PageAccounts) }),
		sidebarSettings(page, func() { e.Nav.Open(env.PageSettings) }),
	}
	s.scroll = s.newScroll()
	return s
}

// Layout draws the sidebar.
func (s *Sidebar) Layout(gtx giode.Context) giode.Dimensions {
	nav := make([]giode.Element, 0, len(s.nav))
	for _, n := range s.nav {
		nav = append(nav, n)
	}
	return s.view(nav).Layout(gtx)
}

func (s *Sidebar) footer() giode.Element {
	busy := s.env.WS.Busy()
	status := idleStatus()
	if busy > 0 {
		status = busyStatus(busy)
	}
	return s.footerView(status)
}

func (s *Sidebar) pinned() giode.Element {
	var rows []giode.Element
	for _, r := range s.env.WS.Repos() {
		if !r.Pinned && !s.recent(r) {
			continue
		}
		rows = append(rows, s.repoLink(r))
		if len(rows) == 12 {
			break
		}
	}
	if len(rows) == 0 {
		rows = append(rows, noPinnedRepos())
	}
	return pinnedList(rows)
}

// recent reports whether a repository is the one open now, so it shows
// in the rail even when not pinned.
func (s *Sidebar) recent(r *core.RepoState) bool {
	cur := s.env.Nav.Current()
	return cur.Page == env.PageRepo && cur.RepoID == r.ID
}

func (s *Sidebar) repoLink(r *core.RepoState) giode.Element {
	id := r.ID
	return giode.Keyed("sidebar-repo", id, func() *giode.PressableElement {
		return repoLinkPressable(r, func(ps giode.PressState) giode.Element {
			repo := s.env.WS.Repo(id)
			if repo == nil {
				return repoLinkBox()
			}
			on := s.recent(repo)
			fg, bg := theme.Muted, giode.Color("transparent")
			if on {
				fg, bg = theme.Text, theme.Selected
			} else if ps.Hovered {
				fg, bg = theme.Text, theme.Hover
			}
			dot := theme.Primary
			switch {
			case repo.Err != nil:
				dot = theme.Danger
			case repo.Status.Behind > 0:
				dot = theme.Info
			case repo.Status.Dirty():
				dot = theme.Warning
			}
			return repoLinkRow(bg, dot, fg, repo)
		}, func(giode.ClickEvent) { s.env.Nav.OpenRepo(id) })
	})
}
