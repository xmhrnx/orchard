package workflow

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
)

// runAction is something that can be done to many runs at once.
type runAction int

const (
	actRerun runAction = iota
	actCancel
	actDelete
)

// View shows a repository's CI runs (GitHub Actions, GitLab
// pipelines, Bitbucket Pipelines) with live status, and re-runs,
// cancels or deletes many at once.
type View struct {
	loads      env.Generation
	fresh      env.Freshness
	env        *env.Env
	repo       *core.RepoState
	account    forge.Account
	slug       string
	linked     bool
	supported  bool
	loading    bool
	loadErr    error
	pollAt     time.Time
	data       workflowsData
	shown      []forge.WorkflowRun
	sel        *components.Selection
	search     *components.SearchBox
	filter     *segmented.Control
	selectAll  *checkbox.Checkbox
	list       *giode.LazyListElement
	bulk       *components.BulkBar
	bulkRerun  *giode.ButtonElement
	bulkCancel *giode.ButtonElement
	bulkDelete *giode.ButtonElement
	runBtn     *giode.ButtonElement
	reload     *components.IconAction
	connect    *giode.ButtonElement
	retry      *giode.ButtonElement
	confirm    *components.ConfirmDialog
	dispatch   *RunWorkflowDialog
}

func (v *View) handleSelectAllChange(on bool) { v.sel.SetAll(v.shownIDs(), on) }

func (v *View) handleConnect() { v.env.Nav.Open(env.PageAccounts) }

func (v *View) handleRunBtn() {
	v.dispatch.Open(v.account, v.slug, v.repo.Status.Branch)
}

func (v *View) listCount() int { return len(v.shown) }

func (v *View) listKey(i int) any { return v.shown[i].ID }

func (v *View) listItem(i int) giode.Element { return v.row(v.shown[i]) }

func (v *View) handleBulkRerun() { v.confirmBulk(actRerun, v.sel.Keys()) }

func (v *View) handleBulkCancel() { v.confirmBulk(actCancel, v.sel.Keys()) }

func (v *View) handleBulkDelete() { v.confirmBulk(actDelete, v.sel.Keys()) }

// New creates the view. Create it once.
func New(e *env.Env) *View {
	v := &View{env: e, sel: components.NewSelection(), confirm: confirm()}
	v.bindSearchControls()
	v.dispatch = NewRunWorkflowDialog(e, func() { v.pollAt = time.Now().Add(3 * time.Second) })
	v.bindRunBtnControls()
	return v
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	if v.linked && !v.loading && (v.pollDue(gtx.Now) || v.fresh.Stale(v.repo, env.HostedEvery)) {
		v.load()
	}
	v.filterRuns()
	caps := v.data.caps
	v.bulkRerun.Disabled(!caps.Rerun)
	v.bulkCancel.Disabled(!caps.Cancel)
	v.bulkDelete.Disabled(!caps.Delete)
	v.runBtn.Disabled(!caps.Dispatch)
	return v.view().Layout(gtx)
}
