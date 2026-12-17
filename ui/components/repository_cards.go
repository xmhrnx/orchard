package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"

	"orchard/internal/core"
	"orchard/ui/theme"
)

// RepoActions are what a repository card can ask for, by repository ID.
type RepoActions struct {
	Open      func(id string)
	Pull      func(id string)
	Fetch     func(id string)
	Push      func(id string)
	Reveal    func(id string)
	Terminal  func(id string)
	CopyPath  func(id string)
	TogglePin func(id string)
	Remove    func(id string)
}

// RepoCard is a repository in the overview: selectable, opens on click,
// with a one-click update and a menu of everything else.
type RepoCard struct {
	repo  *core.RepoState
	open  func(string)
	sel   *Selection
	box   *checkbox.Checkbox
	press *giode.PressableElement
	pull  *IconAction
	more  giode.Element
	menu  *giode.MenuElement
}

// RepoCardFor returns the card of a repository, keeping its state
// across frames.
func RepoCardFor(r *core.RepoState, sel *Selection, act *RepoActions) *RepoCard {
	c := giode.Keyed("repo-card", r.ID, func() *RepoCard { return newRepoCard(r.ID, sel, act) })
	c.repo = r
	return c
}

func newRepoCard(id string, sel *Selection, act *RepoActions) *RepoCard {
	c := &RepoCard{sel: sel, open: act.Open}
	c.bindControls(id, act)
	c.more = c.menu.Trigger(repoCardMore(func() {}))
	return c
}

func (c *RepoCard) action(run func(string)) func() {
	return func() { run(c.repo.ID) }
}

func (c *RepoCard) handleOpen(giode.ClickEvent) { c.open(c.repo.ID) }

func (c *RepoCard) handleSelect(on bool) { c.sel.Set(c.repo.ID, on) }

// Layout draws the card.
func (c *RepoCard) Layout(gtx giode.Context) giode.Dimensions {
	c.box.SetChecked(c.sel.Has(c.repo.ID))
	return c.view().Layout(gtx)
}

func (c *RepoCard) content(s giode.PressState) giode.Element {
	r := c.repo
	bg, shadow := theme.Surface, theme.CardShadow
	switch {
	case s.Pressed:
		bg, shadow = theme.Pressed, theme.ControlShadow
	case s.Hovered:
		bg, shadow = theme.Raised, theme.LiftedShadow
	}
	if c.sel.Has(r.ID) {
		bg = theme.Selected
	}
	return c.contentView(bg, shadow, r)
}

// RepoStatus is the row of pills summarising a repository: incoming and
// outgoing commits, local changes, stashes, or that all is well.
func RepoStatus(r *core.RepoState) giode.Element {
	st := r.Status
	changes := st.ChangeCount()
	clean := !r.AuthFailed && r.Err == nil && st.Behind == 0 && st.Ahead == 0 && changes == 0 && st.Stashes == 0 && (st.Upstream != "" || st.Detached)
	return repoStatusView(r, st, changes, clean)
}
