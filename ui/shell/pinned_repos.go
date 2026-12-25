package shell

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// pinSlot is the most room a pinned repository gets in the bar, in dp.
const pinSlot = 124

// pinnedRepos are the pinned repositories, one click away on every page.
type pinnedRepos struct {
	env *env.Env
}

// visiblePins returns the pinned repositories that fit in width dp.
func visiblePins(repos []*core.RepoState, width int) []*core.RepoState {
	var out []*core.RepoState
	for _, r := range repos {
		if len(out) == width/pinSlot {
			break
		}
		if r.Pinned {
			out = append(out, r)
		}
	}
	return out
}

// Layout draws the ones that fit; the command palette has them all.
func (p *pinnedRepos) Layout(gtx giode.Context) giode.Dimensions {
	const divider = 40
	width := int(float32(gtx.Constraints.Max.X)/gtx.Metric.PxPerDp) - divider
	repos := visiblePins(p.env.WS.Repos(), width)
	links := make([]giode.Element, len(repos))
	for i, r := range repos {
		link := giode.Keyed("pinned", r.ID, func() *pinnedRepo { return newPinnedRepo(p.env, r.Name) })
		link.repo = r
		links[i] = link
	}
	return pinnedReposView(links).Layout(gtx)
}

type pinnedRepo struct {
	env   *env.Env
	repo  *core.RepoState
	press *giode.PressableElement
}

func newPinnedRepo(e *env.Env, name string) *pinnedRepo {
	l := &pinnedRepo{env: e}
	l.press = l.newPress(name)
	return l
}

func (l *pinnedRepo) handleClick(giode.ClickEvent) { l.env.Nav.OpenRepo(l.repo.ID) }

func (l *pinnedRepo) content(ps giode.PressState) giode.Element {
	fg, weight, bg := theme.Muted, giode.FontWeightNormal, giode.Color("transparent")
	if l.env.Nav.Current().RepoID == l.repo.ID {
		fg, weight = theme.Text, giode.FontWeightSemiBold
	}
	if ps.Hovered {
		fg, bg = theme.Text, theme.Hover
	}
	return pinnedRepoView(l.repo.Name, fg, weight, bg, pinDot(l.repo))
}

// pinDot is the colour of the most pressing thing about a repository, or
// "" when nothing is.
func pinDot(r *core.RepoState) giode.Color {
	switch {
	case r.Err != nil || r.AuthFailed || r.Status.HasConflicts():
		return theme.Danger
	case r.Status.Behind > 0:
		return theme.Info
	case r.Status.Dirty():
		return theme.Warning
	case r.Status.Ahead > 0:
		return theme.Accent
	}
	return ""
}

// Layout draws the link.
func (l *pinnedRepo) Layout(gtx giode.Context) giode.Dimensions { return l.press.Layout(gtx) }
