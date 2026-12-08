package screens

import (
	"github.com/xmhrnx/giode"

	"orchard/ui/components"
	"orchard/ui/theme"
)

// rankRow is one entry of a ranking: what, how many, and the value as
// shown.
type rankRow struct {
	label string
	value string
	n     int
}

// RankingCard lists entries with bars relative to the largest:
// contributors by commits, releases by downloads, sites by visitors.
func RankingCard(title, summary string, rows []rankRow, empty string) giode.Element {
	top := 0
	for _, r := range rows {
		top = max(top, r.n)
	}
	body := []giode.Element{
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 12, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(title, theme.Overline)), giode.Text(summary, theme.Caption)),
	}
	if len(rows) == 0 {
		body = append(body, giode.Text(empty, theme.Caption))
	}
	for _, r := range rows {
		share := 0.0
		if top > 0 {
			share = float64(r.n) / float64(top)
		}
		body = append(body, components.ShareBar(r.label, r.value, share, theme.Primary))
	}
	return components.Frame(giode.Styles{FlexGrow: 1, Height: -1, Padding: giode.UniformInset(18), Gap: 12}, body...)
}
