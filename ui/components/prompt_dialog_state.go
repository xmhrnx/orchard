package components

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"
)

// PromptDialog asks for one line of text: a branch name, a tag, a
// commit message.
type PromptDialog struct {
	open         bool
	title, label string
	onSubmit     func(string)
	field        *input.Input
	dlg          *dialog.Dialog
	ok, cancel   *giode.ButtonElement
}

func (d *PromptDialog) handleFieldSubmit(string) { d.submit() }

func (d *PromptDialog) handleCancel() { d.open = false }

// NewPromptDialog creates the dialog. Create it once.
func NewPromptDialog() *PromptDialog {
	d := &PromptDialog{}
	d.bindControls()
	return d
}

// Ask opens the dialog with a prefilled value; fn gets the trimmed text
// when the user saves something non-empty.
func (d *PromptDialog) Ask(title, label, placeholder, initial, action string, fn func(string)) {
	d.title, d.label, d.onSubmit = title, label, fn
	d.field.Placeholder(placeholder)
	d.field.SetText(initial)
	d.field.SelectAll()
	d.ok.Label(action)
	d.open = true
	d.field.Focus()
}

// Close dismisses the dialog without submitting, as when what it asked
// about is no longer on screen.
func (d *PromptDialog) Close() {
	d.open, d.onSubmit = false, nil
}

func (d *PromptDialog) submit() {
	text := strings.TrimSpace(d.field.Text())
	if text == "" {
		return
	}
	d.open = false
	if d.onSubmit != nil {
		d.onSubmit(text)
	}
}

// Layout draws the dialog.
func (d *PromptDialog) Layout(gtx giode.Context) giode.Dimensions { return d.dlg.Layout(gtx) }
