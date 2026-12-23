package components

import "github.com/xmhrnx/giode/v2"

// ShareBar is a labelled row with a bar as long as share (0 to 1) of
// the widest, and its value at the end: a language, a contributor, a
// release's downloads.
func ShareBar(label, value string, share float64, color giode.Color) giode.Element {
	share = min(max(share, 0), 1)
	return shareBarView(label, value, func(gtx giode.Context) giode.Dimensions {
		w := int(float64(gtx.Constraints.Max.X) * share)
		if share > 0 {
			w = max(w, gtx.Dp(6))
		}
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
		return shareBarFill(color).Layout(gtx)
	})
}
