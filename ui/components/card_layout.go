package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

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

// frameBox builds a frame; fillInner makes the surface fill the frame
// even when the content is shorter, for frames sized by their parent.
func frameBox(st giode.Styles, fillInner bool, kids []giode.Element) giode.Element {
	radius := st.BorderRadius
	if radius == 0 {
		radius = theme.RadiusLarge
	}
	inner := st
	inner.BorderRadius = radius - 1
	if inner.Background == "" {
		inner.Background = theme.Surface
	}
	if inner.FlexDirection == "" {
		inner.FlexDirection = giode.FlexDirectionColumn
	}
	inner.Width, inner.Height, inner.FlexGrow = properties.Width(fill(int(st.Width))), properties.Height(fill(int(st.Height))), 0
	if fillInner {
		inner.Width, inner.Height = -1, -1
	}
	inner.Margin = giode.Inset{}
	return frameBoxView(st, radius, inner, kids)
}

// Keep the rim to two stops. Giode clips each extra gradient segment
// with a path covering the panel, which grows the GPU texture atlas.
var frameRim = giode.Linear(180,
	giode.Mix("theme.primary", "theme.border", 0.28),
	giode.Mix("theme.border", "theme.background", 0.5),
)

// fill makes the inner surface fill a frame with a fixed or filling size.
func fill(v int) int {
	if v != 0 {
		return -1
	}
	return 0
}
