package screens

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/chart"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/theme"
)

// TrafficCard charts a repository's daily views and clones, each with
// its unique visitors.
type TrafficCard struct {
	views  *chart.Chart
	clones *chart.Chart
	data   *forge.Traffic
}

// NewTrafficCard creates the card. Create it once.
func NewTrafficCard() *TrafficCard {
	newChart := func() *chart.Chart {
		return giode.Chart(chart.Area).Height(190).Smooth(true).Legend(chart.LegendTop).
			X(chart.Axis{Time: true, NoGrid: true}).Y(chart.Axis{Format: func(v float64) string { return components.Count(int(v)) }})
	}
	return &TrafficCard{views: newChart(), clones: newChart()}
}

// Set shows t; nil hides the card.
func (c *TrafficCard) Set(t *forge.Traffic) {
	c.data = t
	if t == nil {
		return
	}
	c.views.SetSeries(trafficSeries("Views", "Unique visitors", t.Views, t.HasUniques)...)
	c.clones.SetSeries(trafficSeries("Clones", "Unique cloners", t.Clones, t.HasUniques)...)
}

// trafficSeries turns days into a total and, when known, a uniques line.
func trafficSeries(total, uniques string, days []forge.DayCount, withUniques bool) []chart.Series {
	all := chart.Series{Name: total, Color: theme.Primary}
	people := chart.Series{Name: uniques, Color: theme.Info, Kind: chart.Line}
	for _, d := range days {
		x := chart.TimeX(d.Day)
		all.Points = append(all.Points, chart.Point{X: x, Y: float64(d.Count)})
		people.Points = append(people.Points, chart.Point{X: x, Y: float64(d.Uniques)})
	}
	if !withUniques {
		return []chart.Series{all}
	}
	return []chart.Series{all, people}
}

func (c *TrafficCard) half(title, summary string, ch *chart.Chart, empty bool) giode.Element {
	body := giode.Element(ch)
	if empty {
		body = giode.Box(giode.Styles{Width: -1, Height: 190, Justify: giode.JustifyCenter, Align: giode.AlignCenter},
			giode.Text("Nothing in this period", theme.Caption))
	}
	return giode.Stack(giode.Styles{FlexGrow: 1, Gap: 6},
		giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter},
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(title, theme.Overline)), giode.Text(summary, theme.Caption)),
		body,
	)
}

// Layout draws the card.
func (c *TrafficCard) Layout(gtx giode.Context) giode.Dimensions {
	t := c.data
	if t == nil {
		return giode.Box(giode.Styles{}).Layout(gtx)
	}
	period := "last 14 days"
	if !t.HasViews {
		period = "last 30 days"
	}
	parts := []giode.Element{}
	if t.HasViews {
		parts = append(parts, c.half("Views · "+period, uniqueSummary(t.ViewsTotal, t.ViewsUnique, t.HasUniques, "visitor", "visitors"), c.views, len(t.Views) == 0))
	}
	clonesTitle := "Clones · " + period
	if !t.HasViews {
		clonesTitle = "Fetches and clones · " + period
	}
	parts = append(parts, c.half(clonesTitle, uniqueSummary(t.ClonesTotal, t.ClonesUnique, t.HasUniques, "cloner", "cloners"), c.clones, len(t.Clones) == 0))
	return components.Frame(giode.Styles{Width: -1, Padding: giode.UniformInset(18), Gap: 12},
		giode.Row(giode.Styles{Width: -1, Gap: 24, Wrap: giode.WrapNoWrap}, parts...),
	).Layout(gtx)
}

func uniqueSummary(total, unique int, withUniques bool, one, many string) string {
	s := components.Count(total) + " total"
	if withUniques {
		s += " · " + count(unique, one, many)
	}
	return s
}
