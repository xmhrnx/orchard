package insights

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/components"
)

// cards are the detail cards the data has something for.
func (v *View) cards() []giode.Element {
	d := v.data
	var cards []giode.Element
	if v.languages.Visible() {
		cards = append(cards, v.languages)
	}
	if len(d.Contributors) > 0 {
		rows := make([]rankRow, len(d.Contributors))
		for i, c := range d.Contributors {
			rows[i] = rankRow{label: c.Name, value: components.Plural(c.Commits, "commit", "commits"), n: c.Commits}
		}
		cards = append(cards, cardsTopContributors(rows))
	}
	if d.Downloads.Counted {
		var rows []rankRow
		for i, r := range d.Downloads.Releases {
			if i == 8 {
				break
			}
			rows = append(rows, rankRow{label: r.Name, value: components.Count(r.Total), n: r.Total})
		}
		cards = append(cards, cardsDownloadsByRelease(d, rows))
		if len(d.Downloads.Files) > 0 {
			var files []rankRow
			for _, f := range d.Downloads.Files[:min(8, len(d.Downloads.Files))] {
				files = append(files, rankRow{label: f.Name, value: components.Count(f.Total), n: f.Total})
			}
			cards = append(cards, cardsDownloadsByFile(files))
		}
	}
	if t := d.Traffic; t != nil && t.HasViews {
		rows := make([]rankRow, len(t.Referrers))
		for i, r := range t.Referrers {
			rows[i] = rankRow{label: r.Name, value: components.Count(r.Count) + " views · " + components.Plural(r.Uniques, "visitor", "visitors"), n: r.Count}
		}
		cards = append(cards, cardsReferringSites14Days(rows))
		rows = make([]rankRow, len(t.Paths))
		for i, p := range t.Paths {
			rows[i] = rankRow{label: p.Path, value: components.Count(p.Count) + " views · " + components.Plural(p.Uniques, "visitor", "visitors"), n: p.Count}
		}
		cards = append(cards, cardsRepositoryPages14Days(rows))
	}
	if rows := weekdayRows(d.Activity); len(rows) > 0 {
		cards = append(cards, cardsCommitsByWeekday(rows))
	}
	if d.Community != nil {
		cards = append(cards, cardsCommunityCard(d))
	}
	return cards
}
