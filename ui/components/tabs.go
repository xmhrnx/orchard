package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/ui/theme"
)

// Tab is one entry of a TabStrip. Count, when set, shows a number.
type Tab struct {
	Label string
	Count func() int
}

// TabStrip is a row of plain words on a hairline, the active one
// underlined. When they don't fit, the strip scrolls sideways instead of
// wrapping.
type TabStrip struct {
	tabs     []Tab
	active   int
	items    []*giode.PressableElement
	onChange func(int)
	track    *scroll.Scroll
}

// NewTabStrip creates the tabs. Create it once.
func NewTabStrip(onChange func(int), tabs ...Tab) *TabStrip {
	t := &TabStrip{tabs: tabs, onChange: onChange}
	t.track = t.newTrack()
	for i := range tabs {
		t.items = append(t.items, newTabButton(tabs, i, func(s giode.PressState) giode.Element {
			return t.tab(i, s)
		}, func(giode.ClickEvent) { t.Select(i) }))
	}
	return t
}

// Active is the selected tab index.
func (t *TabStrip) Active() int { return t.active }

// Select activates tab i.
func (t *TabStrip) Select(i int) {
	if i == t.active || i < 0 || i >= len(t.tabs) {
		return
	}
	t.active = i
	if t.onChange != nil {
		t.onChange(i)
	}
}

// Layout draws the strip.
func (t *TabStrip) Layout(gtx giode.Context) giode.Dimensions {
	return t.view().Layout(gtx)
}

func (t *TabStrip) row() giode.Element {
	els := make([]giode.Element, len(t.items))
	for i, it := range t.items {
		els[i] = it
	}
	return tabRowView(els)
}

func (t *TabStrip) tab(i int, s giode.PressState) giode.Element {
	tab := t.tabs[i]
	fg, weight, underline := theme.Muted, giode.FontWeightNormal, giode.Color("transparent")
	if i == t.active {
		fg, weight, underline = theme.Text, giode.FontWeightSemiBold, theme.Primary
	} else if s.Hovered {
		fg = theme.Text
	}
	count := 0
	if tab.Count != nil {
		count = tab.Count()
	}
	return tabView(tab, fg, weight, count, underline)
}
