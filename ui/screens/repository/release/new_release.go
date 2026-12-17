package release

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/internal/forge"
	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// CreateDialog drafts or publishes a release on the hosting service.
type CreateDialog struct {
	env         *env.Env
	open        bool
	request     uint64
	suggestions []giode.Element
	account     forge.Account
	slug        string
	caps        forge.ReleaseCaps
	onCreated   func(forge.Account, string, forge.Release)
	tag         *input.Input
	target      *input.Input
	name        *input.Input
	notes       *input.Input
	draft       *checkbox.Checkbox
	prerelease  *checkbox.Checkbox
	generate    *checkbox.Checkbox
	create      *giode.ButtonElement
	cancel      *giode.ButtonElement
	form        *scroll.Scroll
	dlg         *dialog.Dialog
}

// NewCreateDialog creates the dialog; created runs after a release
// was made. Create it once.
func NewCreateDialog(e *env.Env, created func(forge.Account, string, forge.Release)) *CreateDialog {
	d := &CreateDialog{env: e, onCreated: created}
	mono := components.FieldStyle(giode.Styles{FontFamily: theme.Mono})
	d.bindTagControls(mono)
	box := giode.Styles{Background: theme.Primary, BorderColor: theme.CheckOutline, Color: theme.Text}
	d.bindDraftControls(box)
	return d
}

func (d *CreateDialog) content() giode.Element {
	if d.draft.Checked() {
		d.create.Label("Save draft")
	} else {
		d.create.Label("Publish release")
	}
	return d.contentView()
}

// Layout draws the dialog.
func (d *CreateDialog) Layout(gtx giode.Context) giode.Dimensions { return d.dlg.Layout(gtx) }

func (d *CreateDialog) suggest(names []string) {
	d.suggestions = nil
	for _, tag := range gitx.SuggestTags(names) {
		d.suggestions = append(d.suggestions, suggestButton(tag, func() {
			d.tag.SetText(tag)
			d.tag.Focus()
		}))
	}
}
