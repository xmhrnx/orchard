package shell

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/env"
	"orchard/ui/theme"
)

const topBarHeight = 52

// TopBar is the one piece of chrome around every page: where to go, the
// pinned repositories, the command palette and Coffer.
type TopBar struct {
	env    *env.Env
	home   *giode.PressableElement
	links  []*navLink
	pinned *pinnedRepos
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
	t.pinned = &pinnedRepos{env: e}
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
	return t.view(links, t.env.WS.Busy()).Layout(gtx)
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
