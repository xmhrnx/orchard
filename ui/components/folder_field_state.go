package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/ui/env"
)

// FolderField is a path field with a button that opens the system's
// folder picker.
type FolderField struct {
	field  *input.Input
	browse *giode.ButtonElement
}

// NewFolderField creates the field. Create it once.
func NewFolderField(e *env.Env, title string) *FolderField {
	f := &FolderField{}
	f.field = folderFieldNewField()
	f.browse = folderFieldBrowse(func() {
		e.PickFolder(title, f.field.Text(), f.field.SetText)
	})
	return f
}

// Path is the folder entered.
func (f *FolderField) Path() string { return f.field.Text() }

// SetPath fills the field.
func (f *FolderField) SetPath(p string) { f.field.SetText(p) }

// Layout draws the field.
func (f *FolderField) Layout(gtx giode.Context) giode.Dimensions {
	return f.view().Layout(gtx)
}
