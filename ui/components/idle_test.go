package components

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/ui/theme"
)

// Long-running work is updated by background events. Leaving its status
// on screen must not request a new frame just to animate an indicator.
func TestBackgroundIndicatorsSettle(t *testing.T) {
	theme.Install()
	if err := theme.LoadIcons(); err != nil {
		t.Fatal(err)
	}
	for name, view := range map[string]func() giode.Element{
		"workflow":      func() giode.Element { return RunBadge(forge.RunRunning) },
		"activity line": func() giode.Element { return BusyLine(true) },
		"repository":    func() giode.Element { return RepoStatus(&core.RepoState{Busy: "Fetching"}) },
	} {
		t.Run(name, func(t *testing.T) {
			var router input.Router
			var ops op.Ops
			now := time.Now()
			for range 3 {
				ops.Reset()
				gtx := layout.Context{
					Ops: &ops, Source: router.Source(), Now: now,
					Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
					Constraints: layout.Constraints{Max: image.Pt(500, 100)},
				}
				more := ui.Frame(gtx, view())
				router.Frame(&ops)
				_, wake := router.WakeupTime()
				if !more && !wake {
					return
				}
				now = now.Add(time.Second)
			}
			t.Fatal("background status keeps requesting frames")
		})
	}
}
