package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"

	"orchard/ui/theme"
)

// ConfirmDialog asks before doing something that can't be undone.
type ConfirmDialog struct {
	open          bool
	title, body   string
	danger        bool
	onConfirm     func()
	dlg           *dialog.Dialog
	confirm, warn *giode.ButtonElement
	cancel        *giode.ButtonElement
}

func (d *ConfirmDialog) handleCancel() { d.open = false }

// NewConfirmDialog creates the dialog. Create it once and lay it out
// anywhere; it paints over the window while open.
func NewConfirmDialog() *ConfirmDialog {
	d := &ConfirmDialog{}
	run := func() {
		d.open = false
		if d.onConfirm != nil {
			d.onConfirm()
		}
	}
	d.bindControls(run)
	return d
}

// Ask opens the dialog; fn runs if the user confirms.
func (d *ConfirmDialog) Ask(title, body, confirmLabel string, danger bool, fn func()) {
	d.AskWithLabels(title, body, "Cancel", confirmLabel, danger, fn)
}

// AskWithLabels lets the caller name both outcomes when "Cancel" is ambiguous.
func (d *ConfirmDialog) AskWithLabels(title, body, dismissLabel, confirmLabel string, danger bool, fn func()) {
	d.title, d.body, d.danger, d.onConfirm = title, body, danger, fn
	d.cancel.Label(dismissLabel)
	d.confirm.Label(confirmLabel)
	d.warn.Label(confirmLabel)
	d.open = true
}

// Close dismisses the dialog without running anything, as when what it
// asked about is no longer on screen.
func (d *ConfirmDialog) Close() {
	d.open, d.onConfirm = false, nil
}

func (d *ConfirmDialog) content() giode.Element {
	icon, tint, soft := "alert", theme.Warning, theme.AccentSoft
	ok := d.confirm
	if d.danger {
		icon, tint, soft, ok = "trash", theme.Danger, theme.DangerSoft, d.warn
	}
	return d.contentView(soft, icon, tint, ok)
}

// Layout draws the dialog.
func (d *ConfirmDialog) Layout(gtx giode.Context) giode.Dimensions { return d.dlg.Layout(gtx) }

// DialogPanel is the panel style shared by Orchard's dialogs.
func DialogPanel() giode.Styles {
	return giode.Styles{
		Background: theme.Surface, BorderRadius: theme.RadiusLarge, Padding: giode.UniformInset(22),
		BorderWidth: 1, BorderColor: giode.Mix("theme.primary", "theme.border", 0.2),
		BoxShadow: giode.BoxShadow{Y: 24, Blur: 60, Color: "#00000088"},
	}
}
