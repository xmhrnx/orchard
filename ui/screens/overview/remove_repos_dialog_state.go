package overview

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"

	"orchard/ui/components"
	"orchard/ui/env"
)

// RemoveReposDialog removes repositories: from Orchard's list only, or
// with their folders, which go to the system trash. Before deleting it
// names any work that exists nowhere else.
type RemoveReposDialog struct {
	env     *env.Env
	open    bool
	ids     []string
	removed func(ids []string)
	cancel  *giode.ButtonElement
	untrack *giode.ButtonElement
	trash   *giode.ButtonElement
	dlg     *dialog.Dialog
}

func (d *RemoveReposDialog) handleCancel() { d.open = false }

// NewRemoveReposDialog creates the dialog; removed runs with the IDs
// that left the list. Create it once.
func NewRemoveReposDialog(e *env.Env, removed func(ids []string)) *RemoveReposDialog {
	d := &RemoveReposDialog{env: e, removed: removed}
	d.bindControls()
	return d
}

// Ask opens the dialog for repositories.
func (d *RemoveReposDialog) Ask(ids []string) {
	if len(ids) == 0 {
		return
	}
	d.ids, d.open = append([]string(nil), ids...), true
}

func (d *RemoveReposDialog) content() giode.Element {
	repos := d.repos()
	title := fmt.Sprintf("Remove %s?", components.Plural(len(repos), "repository", "repositories"))
	if len(repos) == 1 {
		title = "Remove " + repos[0].Name + "?"
	}
	kids := []giode.Element{
		removalHeading(title),
		removalNote(),
	}
	if risk := atRisk(repos); len(risk) > 0 {
		lines := []giode.Element{warningHeading()}
		for _, l := range risk {
			lines = append(lines, warningLine(l))
		}
		kids = append(kids, removeReposDialogContentStack(lines))
	}
	kids = append(kids, d.contentRow())
	return removeReposDialogContentView(kids)
}

// Layout draws the dialog.
func (d *RemoveReposDialog) Layout(gtx giode.Context) giode.Dimensions { return d.dlg.Layout(gtx) }
