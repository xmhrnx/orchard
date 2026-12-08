package screens

import (
	"fmt"

	"github.com/xmhrnx/giode"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/theme"
)

// CommunityCard shows GitHub's community health score and which of the
// recommended project files exist.
func CommunityCard(c *forge.Community) giode.Element {
	rows := []giode.Element{
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 12, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text("Community standards", theme.Overline)),
			giode.Text(fmt.Sprintf("%d%%", c.Health), giode.Styles{FontSize: 15, FontWeight: giode.FontWeightBold, Color: theme.Primary})),
		components.ShareBar("Health", "", float64(c.Health)/100, theme.Primary),
	}
	for _, f := range c.Files {
		icon, color, state := "check", theme.Primary, "present"
		if !f.Present {
			icon, color, state = "minus", theme.Faint, "missing"
		}
		rows = append(rows, giode.Row(giode.Styles{Width: -1, Gap: 10, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			components.Glyph(icon, 14, color),
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(f.Name, theme.Body)),
			giode.Text(state, theme.Caption),
		))
	}
	return components.Frame(giode.Styles{FlexGrow: 1, Height: -1, Padding: giode.UniformInset(18), Gap: 10}, rows...)
}
