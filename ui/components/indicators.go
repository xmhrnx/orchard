package components

import (
	"math"
	"time"

	"gioui.org/op"
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/theme"
)

// BusyLine is a thin indeterminate progress bar: a glowing emerald
// streak sweeping across, shown while background work runs.
func BusyLine(active bool) giode.Element {
	if !active {
		return busyLineBox()
	}
	return busyLineView(func(p *giode.Painter) {
		w := p.Width()
		t := float64(time.Now().UnixMilli()%1600) / 1600
		x := float32(easeInOut(t)) * (w + 160)
		p.Rect(x-160, 0, 160, 2, 1, giode.Mix("theme.primary", "theme.background", 0.45))
		p.Rect(x-60, 0, 60, 2, 1, theme.Primary)
		p.Context().Execute(op.InvalidateCmd{})
	})
}

func easeInOut(t float64) float64 { return 0.5 - math.Cos(t*math.Pi)/2 }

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
