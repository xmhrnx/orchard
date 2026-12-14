package insights

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/chart"

	"orchard/internal/forge"
)

// languagesShown is how many languages get their own slice; the rest
// are grouped as "Other".
const languagesShown = 6

// LanguagesCard shows what the code is written in, as a donut and a
// list.
type LanguagesCard struct {
	donut *chart.Chart
	langs []forge.Language
}

func formatShare(v float64) string { return percent(v / 100) }

// NewLanguagesCard creates the card. Create it once.
func NewLanguagesCard() *LanguagesCard {
	return &LanguagesCard{donut: languagesCardDonut()}
}

// Set shows langs, largest first.
func (c *LanguagesCard) Set(langs []forge.Language) {
	c.langs = langs
	var names []string
	var shares []float64
	other := 0.0
	for i, l := range langs {
		if i < languagesShown {
			names, shares = append(names, l.Name), append(shares, l.Share*100)
		} else {
			other += l.Share * 100
		}
	}
	if other > 0 {
		names, shares = append(names, "Other"), append(shares, other)
	}
	c.donut.Categories(names...).SetSeries(chart.Series{Name: "Share", Values: shares})
}

// Visible reports whether there is anything to show.
func (c *LanguagesCard) Visible() bool { return len(c.langs) > 0 }

// Layout draws the card.
func (c *LanguagesCard) Layout(gtx giode.Context) giode.Dimensions {
	rows := []giode.Element{}
	for i, l := range c.langs {
		if i == languagesShown {
			break
		}
		color := giode.Color(fmt.Sprintf("theme.chart%d", i+1))
		rows = append(rows, languagesCardRow(color, l))
	}
	return c.view(rows).Layout(gtx)
}

// percent writes a share as a percentage, keeping a decimal for small
// shares.
func percent(share float64) string {
	if share < 0.1 {
		return fmt.Sprintf("%.1f%%", share*100)
	}
	return fmt.Sprintf("%.0f%%", share*100)
}
