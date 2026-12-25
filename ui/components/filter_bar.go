package components

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/theme"
)

// Filter is a choice in a FilterBar. Its colour is the one its items
// carry elsewhere, so the bar doubles as a legend; "" is no colour.
type Filter struct {
	Label string
	Color giode.Color
	Count func() int
}

// FilterBar narrows a list to one state at a time and says how much is
// in each.
type FilterBar struct {
	filters []Filter
	active  int
	items   []giode.Element
}

// NewFilterBar creates the bar, showing the first filter. Create it once.
func NewFilterBar(filters ...Filter) *FilterBar {
	b := &FilterBar{filters: filters}
	for i, f := range filters {
		b.items = append(b.items, filterPress(f.Label, func(s giode.PressState) giode.Element {
			return b.item(i, s)
		}, func(giode.ClickEvent) { b.Select(i) }))
	}
	return b
}

// Active is the chosen filter's index.
func (b *FilterBar) Active() int { return b.active }

// Select chooses filter i, or the first when i is already chosen, so a
// second click lifts the filter.
func (b *FilterBar) Select(i int) {
	if i == b.active {
		i = 0
	}
	b.active = i
}

// Layout draws the bar.
func (b *FilterBar) Layout(gtx giode.Context) giode.Dimensions {
	return filterBarView(b.items).Layout(gtx)
}

func (b *FilterBar) item(i int, s giode.PressState) giode.Element {
	f := b.filters[i]
	count := f.Count()
	fg, bg := theme.Muted, giode.Color("transparent")
	switch {
	case i == b.active:
		fg, bg = theme.Text, giode.Mix("theme.text", "theme.background", 0.13)
	case s.Hovered:
		fg, bg = theme.Text, theme.Hover
	case count == 0:
		fg = theme.Faint
	}
	dot := f.Color
	if dot != "" && count == 0 {
		dot = theme.Faint
	}
	return filterView(f.Label, count, fg, bg, dot)
}
