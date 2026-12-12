package env

// Generation tags a view's background loads so that a result arriving
// after the view moved on, to another repository or a newer load, is
// dropped rather than shown. Use it on the UI goroutine.
type Generation uint64

// Next starts a load, superseding any still running, and returns its
// tag.
func (g *Generation) Next() Generation {
	*g++
	return *g
}

// Current reports whether tag belongs to the latest load.
func (g *Generation) Current(tag Generation) bool { return *g == tag }
