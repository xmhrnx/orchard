package components

import "github.com/xmhrnx/giode/v2"

// BulkBar floats over a list while items are selected, offering the
// actions that apply to all of them at once. It slides up when the
// first item is checked and away when the selection empties.
type BulkBar struct {
	sel     *Selection
	one     string
	many    string
	actions []giode.Element
	clear   *IconAction
	anim    *giode.TransitionElement
}

// NewBulkBar creates the bar for a selection; one and many name the
// items ("tag", "tags"). Create it once.
func NewBulkBar(sel *Selection, one, many string, actions ...giode.Element) *BulkBar {
	b := &BulkBar{sel: sel, one: one, many: many, actions: actions}
	b.bindControls(sel)
	return b
}

func (b *BulkBar) layoutBar(gtx giode.Context) giode.Dimensions {

	return b.layoutBarView().Layout(gtx)
}

func (b *BulkBar) noun() string {
	if b.sel.Count() == 1 {
		return b.one
	}
	return b.many
}

// Layout draws the bar while anything is selected.
func (b *BulkBar) Layout(gtx giode.Context) giode.Dimensions {
	b.anim.SetVisible(b.sel.Count() > 0)
	return b.anim.Layout(gtx)
}
