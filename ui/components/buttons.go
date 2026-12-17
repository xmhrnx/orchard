package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/tooltip"

	"orchard/ui/theme"
)

// ButtonKind is a button's visual weight.
type ButtonKind int

// Button kinds, from loudest to quietest.
const (
	Primary ButtonKind = iota
	Secondary
	Quiet
	Destructive
)

// Button makes a themed button with an optional leading glyph. Create
// it once and lay it out every frame.
func Button(label, icon string, kind ButtonKind, onClick func()) *giode.ButtonElement {
	st := giode.Styles{BorderRadius: theme.Radius, FontSize: 13, Padding: giode.SymmetricInset(14, 8)}
	variant := giode.VariantContained
	switch kind {
	case Primary:
		st.BackgroundGradient = giode.Linear(135, "theme.primary", giode.Mix("theme.primary", "theme.secondary", 0.45))
		st.Color = theme.OnPrimary
	case Secondary:
		st.Background, st.Color = theme.Raised, theme.Text
		st.BorderColor, st.BorderWidth = theme.Hairline, 1
	case Quiet:
		st.Background, st.Color = theme.Text, theme.Text
		variant = giode.VariantGhost
	case Destructive:
		st.Background, st.Color = theme.DangerSoft, theme.Danger
		st.BorderColor, st.BorderWidth = giode.Mix("theme.danger", "theme.surface", 0.35), 1
	}
	b := styledButton(label, st, variant, onClick)
	if icon != "" {
		b.Icon(buttonGlyph(icon))
	}
	return b
}

// IconAction is a compact glyph button with a tooltip.
type IconAction struct {
	tip *tooltip.Tooltip
}

// NewIconAction creates an icon button. Create it once.
func NewIconAction(icon, hint string, onClick func()) *IconAction {
	return &IconAction{tip: actionTooltip(hint, onClick, icon)}
}

// Layout draws the button.
func (a *IconAction) Layout(gtx giode.Context) giode.Dimensions { return a.tip.Layout(gtx) }
