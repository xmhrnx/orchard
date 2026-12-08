package components

import (
	"github.com/xmhrnx/giode"

	"orchard/ui/theme"
)

// StatTile is one headline number: a glyph, the value large, what it
// counts under it, and an optional hint in the corner.
func StatTile(icon, label, value, hint string) giode.Element {
	head := []giode.Element{
		giode.Box(giode.Styles{Width: 28, Height: 28, BorderRadius: 8, Background: theme.PrimarySoft, Justify: giode.JustifyCenter, Align: giode.AlignCenter},
			Glyph(icon, 15, theme.Primary)),
		giode.Box(giode.Styles{FlexGrow: 1}),
	}
	if hint != "" {
		head = append(head, giode.Text(hint, giode.Styles{FontSize: 11, Color: theme.Muted}))
	}
	return Frame(giode.Styles{FlexGrow: 1, Padding: giode.UniformInset(14), Gap: 10},
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, head...),
		giode.Text(value, giode.Styles{FontSize: 24, FontWeight: giode.FontWeightBold, Color: theme.Text}),
		giode.Text(label, theme.Caption),
	)
}
