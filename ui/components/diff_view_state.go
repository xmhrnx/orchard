package components

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
)

// DiffView shows a unified diff in a monospaced, colour-coded list that
// only builds the lines on screen, so huge patches stay smooth.
type DiffView struct {
	lines []gitx.DiffLine
	list  *giode.LazyListElement
}

func (d *DiffView) listCount() int { return len(d.lines) }

func (d *DiffView) listKey(i int) any { return i }

func (d *DiffView) listItem(i int) giode.Element { return diffLine(d.lines[i]) }

func (d *DiffView) listVersion(i int) any { return d.lines[i] }

// NewDiffView creates an empty diff view. Create it once.
func NewDiffView() *DiffView {
	d := &DiffView{}
	d.list = d.newList()
	return d
}

// SetLines replaces the diff shown.
func (d *DiffView) SetLines(lines []gitx.DiffLine) {
	d.lines = lines
	d.list.ScrollToKey(0, giode.LazyAlignStart)
}

// Empty reports whether there is nothing to show.
func (d *DiffView) Empty() bool { return len(d.lines) == 0 }

// Layout draws the diff.
func (d *DiffView) Layout(gtx giode.Context) giode.Dimensions { return d.list.Layout(gtx) }
