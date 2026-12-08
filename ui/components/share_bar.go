package components

import (
	"github.com/xmhrnx/giode"

	"orchard/ui/theme"
)

// ShareBar is a labelled row with a bar as long as share (0 to 1) of
// the widest, and its value at the end: a language, a contributor, a
// release's downloads.
func ShareBar(label, value string, share float64, color giode.Color) giode.Element {
	share = min(max(share, 0), 1)
	return giode.Stack(giode.Styles{Width: -1, Gap: 5},
		giode.Row(giode.Styles{Width: -1, Gap: 10, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(label, theme.Ellipsis(theme.Body))),
			giode.Text(value, theme.CodeDim),
		),
		giode.Box(giode.Styles{Width: -1, Height: 6, BorderRadius: 3, Background: theme.Sunken},
			giode.Raw(func(gtx giode.Context) giode.Dimensions {
				w := int(float64(gtx.Constraints.Max.X) * share)
				if share > 0 {
					w = max(w, gtx.Dp(6))
				}
				gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
				return giode.Box(giode.Styles{Width: -1, Height: 6, BorderRadius: 3, Background: color}).Layout(gtx)
			}),
		),
	)
}
