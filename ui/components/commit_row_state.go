package components

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
	"orchard/internal/graph"
	"orchard/ui/theme"
)

// CommitRowState is how a history row is shown.
type CommitRowState struct {
	Head     bool
	Selected bool
	Hovered  bool
	// Compact drops the author column and shows fewer ref badges, for
	// when a detail panel shares the width.
	Compact bool
	// New marks a commit that arrived since the history was last shown.
	New bool
}

// CommitRow is one line of the history: graph, refs, subject, author,
// hash and age. Its background reflects selection and hover.
func CommitRow(c gitx.Commit, row graph.Row, lanes int, st CommitRowState) giode.Element {
	head, selected, hovered := st.Head, st.Selected, st.Hovered
	maxRefBadges := 3
	if st.Compact {
		maxRefBadges = 1
	}
	bg := giode.Color("transparent")
	switch {
	case selected:
		bg = theme.Selected
	case hovered:
		bg = theme.Hover
	}
	subjectStyle := theme.Body
	if head {
		subjectStyle = theme.Strong
	}
	return commitRowView(bg, row, lanes, c, subjectStyle, maxRefBadges, st)
}
