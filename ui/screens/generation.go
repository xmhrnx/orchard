package screens

// generation tags a view's background loads so that a result arriving
// after the view moved on, to another repository or a newer load, is
// dropped rather than shown. Use it on the UI goroutine.
type generation uint64

// next starts a load, superseding any still running, and returns its
// tag.
func (g *generation) next() generation {
	*g++
	return *g
}

// current reports whether tag belongs to the latest load.
func (g *generation) current(tag generation) bool { return *g == tag }
