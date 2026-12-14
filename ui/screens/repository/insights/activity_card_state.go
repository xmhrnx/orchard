package insights

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/chart"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/theme"
)

func weekdayRows(weeks []forge.WeekCount) []rankRow {
	var totals [7]int
	if len(weeks) == 0 {
		return nil
	}
	for _, week := range weeks {
		if len(week.Days) != 7 {
			return nil
		}
		for i, n := range week.Days {
			totals[i] += n
		}
	}
	rows := make([]rankRow, 0, 7)
	for i := range 7 {
		day := time.Weekday((i + 1) % 7)
		rows = append(rows, rankRow{label: day.String(), n: totals[day], value: components.Count(totals[day])})
	}
	return rows
}

// ActivityCard charts commits per week over the last year.
type ActivityCard struct {
	bars    *chart.Chart
	weeks   []forge.WeekCount
	pending bool
}

func formatCount(v float64) string { return components.Count(int(v)) }

// NewActivityCard creates the card. Create it once.
func NewActivityCard() *ActivityCard {
	return &ActivityCard{bars: activityCardBars()}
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
	summary := components.Plural(total, "commit", "commits") + " over 52 weeks"
	if c.pending {
		body = activityCardBody()
		summary = ""
	}
	return activityCardView(summary, body).Layout(gtx)
}
