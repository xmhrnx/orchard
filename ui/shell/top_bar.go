package shell

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// topBarHeight matches the low treeline, whose horizon is the bar's
// lower edge.
const topBarHeight = 52

// TopBar is the one piece of chrome around every page: where to go, the
// orchard in miniature to move between repositories, the command
// palette and Coffer. The repository list shows its own, taller
// treeline, so the bar leaves it out there.
type TopBar struct {
	env    *env.Env
	home   *giode.PressableElement
	links  []*navLink
	trees  *components.Treeline
	search *giode.PressableElement
	coffer func() giode.Element
}

// NewTopBar creates the bar; openPalette opens the command palette and
// coffer returns the connection's button. Create it once.
func NewTopBar(e *env.Env, openPalette func(), coffer func() giode.Element) *TopBar {
	t := &TopBar{env: e, coffer: coffer}
	for _, d := range []struct {
		label string
		pages []env.Page
	}{
		{"Repositories", []env.Page{env.PageRepos, env.PageRepo}},
		{"Clone", []env.Page{env.PageClone}},
		{"Accounts", []env.Page{env.PageAccounts}},
		{"Settings", []env.Page{env.PageSettings}},
	} {
		t.links = append(t.links, newNavLink(e, d.label, d.pages))
	}
	t.trees = components.NewLowTreeline(e.WS.Repos, e.Nav.OpenRepo, func() string { return e.Nav.Current().RepoID })
	t.bindControls(openPalette)
	return t
}

func (t *TopBar) handleHome(giode.ClickEvent) { t.env.Nav.Open(env.PageRepos) }

// Layout draws the bar.
func (t *TopBar) Layout(gtx giode.Context) giode.Dimensions {
	links := make([]giode.Element, len(t.links))
	for i, l := range t.links {
		links[i] = l
	}
	middle, horizon := giode.Element(t.trees), true
	if t.env.Nav.Current().Page == env.PageRepos {
		middle, horizon = nil, false
	}
	return t.view(links, middle, horizon, t.env.WS.Busy()).Layout(gtx)
}

// navLink is a destination in the bar, bright while it is on screen.
type navLink struct {
	env   *env.Env
	label string
	pages []env.Page // the first is where it goes
	press *giode.PressableElement
}

func newNavLink(e *env.Env, label string, pages []env.Page) *navLink {
	l := &navLink{env: e, label: label, pages: pages}
	l.press = l.newPress(label)
	return l
}

func (l *navLink) handleClick(giode.ClickEvent) { l.env.Nav.Open(l.pages[0]) }

func (l *navLink) content(ps giode.PressState) giode.Element {
	fg, weight, bg := theme.Muted, giode.FontWeightNormal, giode.Color("transparent")
	for _, p := range l.pages {
		if l.env.Nav.Current().Page == p {
			fg, weight = theme.Text, giode.FontWeightSemiBold
		}
	}
	if ps.Hovered {
		fg, bg = theme.Text, theme.Hover
	}
	return l.view(fg, weight, bg)
}

// Layout draws the link.
func (l *navLink) Layout(gtx giode.Context) giode.Dimensions { return l.press.Layout(gtx) }
