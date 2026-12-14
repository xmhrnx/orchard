package branch

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/env"
)

// View lists local and remote branches for switching, merging
// and cleaning up several at once.
type View struct {
	gen      env.Generation
	env      *env.Env
	repo     *core.RepoState
	branches []gitx.Branch
	revision int
	shown    []gitx.Branch
	sel      *components.Selection
	search   *components.SearchBox
	scope    *segmented.Control
	list     *giode.LazyListElement
	bulk     *components.BulkBar
	create   *giode.ButtonElement
	prune    *giode.ButtonElement
	reload   *components.IconAction
	prompt   *components.PromptDialog
	confirm  *components.ConfirmDialog
}

func (v *View) listCount() int { return len(v.shown) }

func (v *View) listKey(i int) any { return branchKey(v.shown[i]) }

func (v *View) listItem(i int) giode.Element { return v.row(v.shown[i]) }

func (v *View) handleDelete() { v.confirmDelete(false) }

func (v *View) handleForceDelete() { v.confirmDelete(true) }

// New creates the view. Create it once.
func New(e *env.Env) *View {
	v := &View{env: e, sel: components.NewSelection()}
	v.bindControls()
	return v
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	if v.repo != nil && v.repo.Revision != v.revision {
		v.load() // a pull, fetch or checkout changed the branches
	}
	v.filter()

	return v.view().Layout(gtx)
}
