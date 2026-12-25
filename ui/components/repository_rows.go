package components

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"

	"orchard/internal/core"
	"orchard/ui/theme"
)

// repoRowHeight keeps many repositories in view at once.
const repoRowHeight = 42

// RepoActions are what a repository row can ask for, by repository ID.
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

// RepoRow is a repository in the overview: selectable, opens on click,
// with a one-click update and a menu of everything else.
type RepoRow struct {
	repo  *core.RepoState
	open  func(string)
	sel   *Selection
	box   *checkbox.Checkbox
	press *giode.PressableElement
	pull  *IconAction
	more  giode.Element
	menu  *giode.MenuElement
}

// RepoRowFor returns the row of a repository, keeping its state
// across frames.
func RepoRowFor(r *core.RepoState, sel *Selection, act *RepoActions) *RepoRow {
	c := giode.Keyed("repo-row", r.ID, func() *RepoRow { return newRepoRow(r.ID, sel, act) })
	c.repo = r
	return c
}

func newRepoRow(id string, sel *Selection, act *RepoActions) *RepoRow {
	c := &RepoRow{sel: sel, open: act.Open}
	c.bindControls(id, act)
	c.more = c.menu.Trigger(repoRowMore(func() {}))
	return c
}

func (c *RepoRow) action(run func(string)) func() {
	return func() { run(c.repo.ID) }
}

func (c *RepoRow) handleOpen(giode.ClickEvent) { c.open(c.repo.ID) }

func (c *RepoRow) handleSelect(on bool) { c.sel.Set(c.repo.ID, on) }

// Layout draws the row.
func (c *RepoRow) Layout(gtx giode.Context) giode.Dimensions {
	c.box.SetChecked(c.sel.Has(c.repo.ID))
	return c.view().Layout(gtx)
}

func (c *RepoRow) content(s giode.PressState) giode.Element {
	bg := giode.Color("transparent")
	switch {
	case c.sel.Has(c.repo.ID):
		bg = theme.Selected
	case s.Hovered:
		bg = theme.Hover
	}
	return c.contentView(bg, c.repo)
}

// errorText is why a repository can't be used, on one line.
func errorText(r *core.RepoState) string {
	if r.Err == nil {
		return ""
	}
	return strings.Join(strings.Fields(r.Err.Error()), " ")
}

// RepoStatus is the row of pills summarising a repository: incoming and
// outgoing commits, local changes, stashes, or that all is well.
func RepoStatus(r *core.RepoState) giode.Element {
	st := r.Status
	changes := st.ChangeCount()
	return repoStatusView(r, st, changes, IsClean(r) && st.Stashes == 0)
}

// IsClean reports whether a repository has nothing to pull, push, commit
// or repair.
func IsClean(r *core.RepoState) bool {
	st := r.Status
	return r.Loaded && !r.AuthFailed && r.Err == nil && st.Behind == 0 && st.Ahead == 0 && st.ChangeCount() == 0 && (st.Upstream != "" || st.Detached)
}
