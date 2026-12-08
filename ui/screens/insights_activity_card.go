package screens

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/chart"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/theme"
)

// ActivityCard charts commits per week over the last year.
type ActivityCard struct {
	bars    *chart.Chart
	weeks   []forge.WeekCount
	pending bool
}

// NewActivityCard creates the card. Create it once.
func NewActivityCard() *ActivityCard {
	return &ActivityCard{bars: giode.Chart(chart.Bar).Height(150).Legend(chart.LegendNone).
		X(chart.Axis{NoGrid: true}).Y(chart.Axis{Format: func(v float64) string { return components.Count(int(v)) }})}
}

// Set shows weeks; pending says the service is still counting them.
func (c *ActivityCard) Set(weeks []forge.WeekCount, pending bool) {
	c.weeks, c.pending = weeks, pending
	// Bars are drawn on a category axis, one category per week.
	labels := make([]string, len(weeks))
	s := chart.Series{Name: "Commits", Color: theme.Primary, Values: make([]float64, len(weeks))}
	for i, w := range weeks {
		labels[i] = w.Week.Format("Jan 2")
		s.Values[i] = float64(w.Count)
	}
	c.bars.Categories(labels...).SetSeries(s)
}

// Visible reports whether there is anything to show.
func (c *ActivityCard) Visible() bool { return len(c.weeks) > 0 || c.pending }

// Layout draws the card.
func (c *ActivityCard) Layout(gtx giode.Context) giode.Dimensions {
	total := 0
	for _, w := range c.weeks {
		total += w.Count
	}
	body := giode.Element(c.bars)
	summary := count(total, "commit", "commits") + " this year"
	if c.pending {
		body = giode.Row(giode.Styles{Width: -1, Height: 150, Gap: 8, Justify: giode.JustifyCenter, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 14, Height: 14, Color: theme.Primary}),
			giode.Text("GitHub is still counting; this fills in shortly.", theme.Caption))
		summary = ""
	}
	return components.Frame(giode.Styles{Width: -1, Padding: giode.UniformInset(18), Gap: 10},
		giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 12, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text("Commit activity · last 52 weeks", theme.Overline)), giode.Text(summary, theme.Caption)),
		body,
	).Layout(gtx)
}
