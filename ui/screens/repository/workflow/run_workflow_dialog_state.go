package workflow

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/internal/forge"
	"orchard/ui/env"
)

// RunWorkflowDialog starts a workflow by hand on a branch or tag.
type RunWorkflowDialog struct {
	env        *env.Env
	open       bool
	request    env.Generation
	submitting bool
	account    forge.Account
	slug       string
	workflows  []forge.Workflow
	loading    bool
	onStarted  func()
	pick       *dropdown.Select
	ref        *input.Input
	start      *giode.ButtonElement
	cancel     *giode.ButtonElement
	dlg        *dialog.Dialog
}

func (d *RunWorkflowDialog) handleRefSubmit(string) { d.submit() }

// NewRunWorkflowDialog creates the dialog; started runs after a
// workflow was started. Create it once.
func NewRunWorkflowDialog(e *env.Env, started func()) *RunWorkflowDialog {
	d := &RunWorkflowDialog{env: e, onStarted: started}
	d.bindControls()
	return d
}

func (d *RunWorkflowDialog) content() giode.Element {
	d.start.Disabled(d.submitting || d.loading || len(d.workflows) == 0)
	return d.contentView()
}

// Layout draws the dialog.
func (d *RunWorkflowDialog) Layout(gtx giode.Context) giode.Dimensions { return d.dlg.Layout(gtx) }
