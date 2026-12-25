package theme

import (
	"time"

	"github.com/xmhrnx/giode/v2"
)

// Colors derived from the palette. Mixing theme tokens yields
// color-mix values that follow light/dark switches.
var (
	Canvas  giode.Color = "theme.background"
	Surface giode.Color = "theme.surface"
	// Ground is what pages stand on, below the horizon under the top bar.
	Ground = giode.Mix("theme.surface", "theme.background", 0.5)
	// Wood is the trunks and boughs of the repositories' trees.
	Wood                   = giode.Mix("#94795A", "theme.background", 0.8)
	WoodBroken             = giode.Mix("theme.danger", "theme.background", 0.55)
	Raised                 = giode.Mix("theme.text", "theme.surface", 0.035)
	Sunken                 = giode.Mix("theme.background", "theme.surface", 0.5)
	Hover                  = giode.Mix("theme.text", "theme.surface", 0.06)
	Pressed                = giode.Mix("theme.text", "theme.surface", 0.10)
	Hairline   giode.Color = "theme.border"
	// Edge outlines what floats over a page: dialogs, menus, panels.
	Edge = giode.Mix("theme.text", "theme.border", 0.16)
	// Action fills the main button of a page: deep leaf, so that light
	// text stays legible on it.
	Action                  = giode.Mix("theme.success", "theme.background", 0.4)
	Text        giode.Color = "theme.text"
	Muted       giode.Color = "theme.muted"
	Faint                   = giode.Mix("theme.muted", "theme.surface", 0.6)
	Primary     giode.Color = "theme.primary"
	OnPrimary   giode.Color = "theme.onprimary"
	Accent      giode.Color = "theme.accent"
	Success     giode.Color = "theme.success"
	Danger      giode.Color = "theme.danger"
	Warning     giode.Color = "theme.warning"
	Info        giode.Color = "theme.info"
	PrimarySoft             = giode.Mix("theme.primary", "theme.surface", 0.14)
	AccentSoft              = giode.Mix("theme.accent", "theme.surface", 0.16)
	DangerSoft              = giode.Mix("theme.danger", "theme.surface", 0.14)
	InfoSoft                = giode.Mix("theme.info", "theme.surface", 0.14)
	SuccessSoft             = giode.Mix("theme.success", "theme.surface", 0.14)
	WarningSoft             = giode.Mix("theme.warning", "theme.surface", 0.14)
	Selected                = giode.Mix("theme.primary", "theme.surface", 0.10)
)

// Corner radii.
const (
	RadiusSmall = 5
	Radius      = 7
	RadiusLarge = 10
	RadiusPill  = 999
)

// Gutter is the space beside every page and the top bar.
const Gutter = 28

// PageWidth is the widest a page of forms or cards gets, centred.
const PageWidth = 960

// Motion.
const (
	Quick  = 140 * time.Millisecond
	Smooth = 260 * time.Millisecond
)

// HoverFade animates hover colour changes on boxes.
var HoverFade = giode.StyleTransition{Duration: Quick, Easing: giode.EaseOut}

// Text styles.
var (
	Display  = giode.Styles{FontSize: 27, FontFamily: Title, FontWeight: giode.FontWeightSemiBold, Color: Text}
	Heading  = giode.Styles{FontSize: 18, FontFamily: Title, FontWeight: giode.FontWeightSemiBold, Color: Text}
	Body     = giode.Styles{FontSize: 13.5, Color: Text}
	Strong   = giode.Styles{FontSize: 13.5, FontWeight: giode.FontWeightSemiBold, Color: Text}
	Caption  = giode.Styles{FontSize: 12, Color: Muted}
	Overline = giode.Styles{FontSize: 12.5, FontWeight: giode.FontWeightSemiBold, Color: Muted}
	Code     = giode.Styles{FontSize: 12.5, FontFamily: Mono, Color: Text}
	CodeDim  = giode.Styles{FontSize: 12, FontFamily: Mono, Color: Muted}
)

// Ellipsis makes a text style end in "…" on one line.
func Ellipsis(st giode.Styles) giode.Styles {
	st.TextOverflow = giode.TextOverflowEllipsis
	st.MaxLines = 1
	return st
}

// Tinted returns a text style recoloured.
func Tinted(st giode.Styles, c giode.Color) giode.Styles {
	st.Color = c
	return st
}
