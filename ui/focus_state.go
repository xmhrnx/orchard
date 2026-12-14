package ui

import (
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/op/clip"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
)

// Giode records the press, but a click that opens or dismisses a dialog
// can finish several frames later. Keep that focus change in pointer mode
// without disabling the focus ring for keyboard navigation.
func (r *Root) pointerFocus(gtx giode.Context) {
	for {
		ev, ok := gtx.Source.Event(pointer.Filter{Target: r, Kinds: pointer.Release})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Release {
			kit.NotePress(e.Source == pointer.Touch)
		}
	}
}

func (r *Root) listenForClicks() giode.Element {
	return listenForClicksView(func(gtx giode.Context) giode.Dimensions {
		defer pointer.PassOp{}.Push(gtx.Ops).Pop()
		defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
		event.Op(gtx.Ops, r)
		return giode.Dimensions{}
	})
}
