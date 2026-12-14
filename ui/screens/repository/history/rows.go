package history

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/graph"
)

func (v *View) listPane() giode.Element {
	if len(v.data.commits) == 0 {
		if v.loading {
			return loadingCommits()
		}
		return commitListNoCommitsYet()
	}
	return v.listPaneView()
}

func (v *View) row(i int) giode.Element {
	hash := v.data.commits[i].Hash
	return giode.Keyed("history-row", hash, func() *giode.PressableElement {
		return v.rowPressable(i, func(s giode.PressState) giode.Element {
			idx := v.indexOf(hash)
			if idx < 0 {
				return historyRowBox()
			}
			c := v.data.commits[idx]
			row, lanes := v.data.layout.Rows[idx], v.data.layout.Lanes
			if v.search.Query() != "" {
				row, lanes = graph.Row{Color: row.Color}, 1
			}
			return v.commitRow(c, row, lanes, hash, s)
		}, func(giode.ClickEvent) {
			idx := v.indexOf(hash)
			if idx < 0 {
				return
			}
			v.selected = hash
			v.panel.Show(v.repo, v.data.commits[idx])
		})
	})
}
