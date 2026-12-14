package changes

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/env"
)

// View is the work in progress: staged and unstaged files, the
// diff of the one selected, and the commit box.
type View struct {
	env        *env.Env
	repoID     string
	selected   *fileSel
	lines      []gitx.DiffLine
	checked    int
	diff       *components.DiffView
	files      *scroll.Scroll
	message    *input.Input
	amend      *checkbox.Checkbox
	commit     *giode.ButtonElement
	commitPush *giode.ButtonElement
	stageAll   *components.IconAction
	unstageAll *components.IconAction
	discardAll *components.IconAction
	stageOne   *giode.ButtonElement
	unstageOne *giode.ButtonElement
	discardOne *giode.ButtonElement
	confirm    *components.ConfirmDialog
}

func (v *View) handleCommit() { v.doCommit(false) }

func (v *View) handleCommitPush() { v.doCommit(true) }

func (v *View) handleStageAll() { v.stage(nil) }

func (v *View) handleUnstageAll() { v.unstage(nil) }

func (v *View) handleStageOne() { v.stage([]string{v.selected.change.Path}) }

func (v *View) handleUnstageOne() { v.unstage([]string{v.selected.change.Path}) }

// New creates the view. Create it once.
func New(e *env.Env) *View {
	v := &View{env: e, diff: diffPane(), confirm: confirm()}
	v.bindControls()
	return v
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	if r := v.repo(); !r.Loaded || r.Status.SummaryOnly() {
		// A summary has no staged paths. Never interpret it as permission
		// to stage the entire work tree.
		if r.Err != nil {
			return failedToReadChanges(r).Layout(gtx)
		}
		return viewContent().Layout(gtx)
	}
	if r := v.repo(); r.Checked != v.checked {
		v.checked = r.Checked
		v.resync()
	}
	busy := v.repo().Busy != ""
	v.commit.Loading(v.repo().Busy == "Committing").Disabled(busy)
	v.commitPush.Disabled(busy)
	return v.view().Layout(gtx)
}
