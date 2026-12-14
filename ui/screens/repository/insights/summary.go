package insights

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/ui/components"
)

// content is the scrolling page.
func (v *View) content() giode.Element {
	kids := []giode.Element{v.overviewFacts(), v.tiles()}
	if v.data.Pages != nil {
		kids = append(kids, v.pagesCard(v.data.Pages))
	}
	for _, n := range v.data.Notes {
		kids = append(kids, reportContentRow(n))
	}
	if v.data.Traffic != nil {
		kids = append(kids, v.traffic)
	}
	if v.activity.Visible() {
		kids = append(kids, v.activity)
	}
	kids = append(kids, components.CardPairs(v.cards())...)
	return reportContentView(kids)
}

func (v *View) body() giode.Element {
	switch {
	case !v.linked:
		host := "this repository's host"
		if loc, ok := forge.ParseRemote(v.repo.Origin); ok {
			host = loc.Host
		}
		return v.emptyState(host)
	case !v.supported:
		return v.noInsightsHere()
	case v.loadErr != nil:
		return v.failedToLoadInsights()
	case !v.loaded:
		return loadingInsights()
	}
	return v.page
}

// tiles are the headline numbers the service reports.
func (v *View) tiles() giode.Element {
	o, d := v.data.Overview, v.data
	tiles := []giode.Element{
		tilesStars(o),
		tilesForks(o),
	}
	if o.HasWatchers {
		tiles = append(tiles, tilesWatching(o))
	}
	tiles = append(tiles, tilesOpenIssues(o))
	if o.HasPulls {
		tiles = append(tiles, tilesOpenPRs(o))
	}
	if d.Downloads.Counted {
		tiles = append(tiles, tilesDownloads(d))
	}
	if t := d.Traffic; t != nil && t.HasViews {
		tiles = append(tiles, tilesRepoViews(t))
	}
	if t := d.Traffic; t != nil {
		hint := "14 days"
		if !t.HasViews {
			hint = "30 days"
		}
		tiles = append(tiles, tilesClones(t, hint))
	}
	return responsiveTiles(func(gtx giode.Context) giode.Dimensions {
		if gtx.Constraints.Max.X < len(tiles)*gtx.Dp(120) {
			mid := (len(tiles) + 1) / 2
			return twoTileRows(tiles, mid).Layout(gtx)
		}
		return tilesRow(tiles).Layout(gtx)
	})
}
