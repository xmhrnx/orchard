// Package shell is the app chrome around the screens: the window's
// title bar, the sidebar and the command palette.
package shell

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/titlebar"

	"orchard/ui/theme"
)

// WindowBar keeps the window's title in step with the page. On macOS it
// is the strip under the transparent native title bar: the page title
// centred, room for the traffic lights and a drag area. Elsewhere the
// system draws the title bar and this takes no space.
type WindowBar struct {
	app   *giode.App
	bar   *titlebar.TitleBar
	title string
}

// NewWindowBar creates the bar. Create it once.
func NewWindowBar(app *giode.App) *WindowBar {
	w := &WindowBar{app: app}
	if unifiedTitleBar {
		w.bar = giode.TitleBar(app, "Orchard", giode.Styles{
			Background: theme.Canvas, Color: theme.Muted, FontSize: 12.5,
			BorderWidth: 1, BorderColor: giode.Mix("theme.border", "theme.background", 0.4),
		}).Variant(giode.TitleBarMac).NativeButtons().TitlePlacement(giode.TitleBarTitleCenter).TitleMaxWidth(420)
	}
	return w
}

// SetTitle shows the current page in the title bar and in the window's
// title, which the taskbar, Dock and window switcher show.
func (w *WindowBar) SetTitle(page string) {
	if page == w.title {
		return
	}
	w.title = page
	full := "Orchard"
	if page != "" && page != "Orchard" {
		full = page + " — Orchard"
	}
	w.app.SetTitle(full)
	if w.bar != nil {
		w.bar.Title(page)
	}
}

// Layout draws the strip on macOS and nothing elsewhere.
func (w *WindowBar) Layout(gtx giode.Context) giode.Dimensions {
	if w.bar == nil {
		return giode.Dimensions{}
	}
	return w.bar.Layout(gtx)
}
