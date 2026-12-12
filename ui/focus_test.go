package ui

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/kit"
	"github.com/xmhrnx/giode/v2/ui/elements"
)

func TestFocusAfterLongClickAndKeyboardNavigation(t *testing.T) {
	var router input.Router
	root := &Root{}
	first, second := new(int), new(int)
	var a, b bool
	frame := func() {
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Source: router.Source(), Constraints: layout.Exact(image.Pt(120, 60))}
		giode.Frame(gtx, giode.Raw(func(gtx giode.Context) giode.Dimensions {
			root.pointerFocus(gtx)
			elements.RegisterOverlay(root.listenForClicks)
			defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
			for _, target := range []*int{first, second} {
				for {
					if _, ok := gtx.Event(key.FocusFilter{Target: target}); !ok {
						break
					}
				}
				event.Op(gtx.Ops, target)
			}
			a, b = kit.FocusVisible(gtx, first), kit.FocusVisible(gtx, second)
			return giode.Dimensions{}
		}))
		router.Frame(&ops)
	}
	frame()
	router.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Position: f32.Pt(5, 5), Buttons: pointer.ButtonPrimary})
	for range 6 {
		frame()
	}
	router.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(5, 5)})
	frame()
	router.Source().Execute(key.FocusCmd{Tag: first})
	frame()
	frame()
	if !router.Source().Focused(first) || a {
		t.Fatal("pointer focus should have no outline")
	}
	for range 4 {
		frame()
	}
	router.Source().Execute(key.FocusCmd{Tag: second})
	frame()
	frame()
	if !b {
		t.Fatal("keyboard focus lost its outline")
	}
}
