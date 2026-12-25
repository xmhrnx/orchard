package components

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/theme"
)

// CardPairs lays out the smaller cards two to a row.
func CardPairs(cards []giode.Element) []giode.Element {
	var rows []giode.Element
	for i := 0; i < len(cards); i += 2 {
		// Each card sits in a growing box: a card that is a component
		// rather than a styled element can't ask to grow itself.
		var row []giode.Element
		for _, c := range cards[i:min(i+2, len(cards))] {
			row = append(row, cardSlot(c))
		}
		if len(row) == 1 {
			row = append(row, emptyCardSlot())
		}
		rows = append(rows, cardPairsRow(row))
	}
	return rows
}

// frameBox builds a frame; fillInner makes it fill the space its parent
// gives it even when the content is shorter.
func frameBox(st giode.Styles, fillInner bool, kids []giode.Element) giode.Element {
	if st.BorderRadius == 0 {
		st.BorderRadius = theme.RadiusLarge
	}
	if st.Background == "" {
		st.Background = theme.Surface
	}
	if st.FlexDirection == "" {
		st.FlexDirection = giode.FlexDirectionColumn
	}
	if fillInner && st.Height == 0 && st.FlexGrow == 0 {
		st.Height = -1
	}
	st.BorderWidth, st.BorderColor = 1, theme.Hairline
	return frameBoxView(st, kids)
}
