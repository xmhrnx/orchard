// Package graph lays out a commit history as lanes for drawing a tree:
// each commit gets a column, and each row lists the line segments that
// connect it to its neighbours.
package graph

import (
	"slices"
	"sort"
)

// Half says which half of a row a segment spans.
type Half int

// Segment halves: Top runs from the row's top edge to its middle, Bottom
// from the middle to the bottom edge.
const (
	Top Half = iota
	Bottom
)

// Segment is a line inside one row, from FromLane to ToLane.
type Segment struct {
	FromLane int
	ToLane   int
	Half     Half
	Color    int
}

// Row is the drawing of one commit.
type Row struct {
	Lane     int
	Color    int
	Segments []Segment
}

// Node is the minimal commit shape the layout needs.
type Node struct {
	Hash    string
	Parents []string
}

// Layout is the result of laying out a history.
type Layout struct {
	rows    []Row
	Lanes   int
	through [][]span
}

// A straight lane crossing many unrelated commits costs one span instead
// of two segments per commit. Spans in a lane are ordered and disjoint.
type span struct{ first, last, color int }

func (l *Layout) pass(lane, i, color int) {
	for len(l.through) <= lane {
		l.through = append(l.through, nil)
	}
	runs := l.through[lane]
	if n := len(runs); n > 0 && runs[n-1].last == i-1 && runs[n-1].color == color {
		runs[n-1].last = i
		return
	}
	l.through[lane] = append(runs, span{i, i, color})
}

// Row expands the straight lines only for rows the list displays.
func (l Layout) Row(i int) Row {
	row := l.rows[i]
	row.Segments = slices.Clip(row.Segments)
	for j, runs := range l.through {
		k := sort.Search(len(runs), func(k int) bool { return runs[k].last >= i })
		if k < len(runs) && runs[k].first <= i {
			row.Segments = append(row.Segments,
				Segment{FromLane: j, ToLane: j, Half: Top, Color: runs[k].color},
				Segment{FromLane: j, ToLane: j, Half: Bottom, Color: runs[k].color})
		}
	}
	return row
}

// lane is a column waiting for the commit Hash to appear.
type lane struct {
	hash  string
	color int
}

// Compute lays out nodes given newest first, as git log prints them.
func Compute(nodes []Node) Layout {
	var (
		lanes     []lane
		nextColor int
		out       = Layout{rows: make([]Row, 0, len(nodes))}
	)
	newColor := func() int { c := nextColor; nextColor++; return c }

	// Parents outside the loaded range (a shallow clone, or a history
	// cut at a limit) never arrive; a lane waiting for one would stay
	// open forever and push every later lane sideways.
	present := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		present[n.Hash] = true
	}

	for i, n := range nodes {
		parents := n.Parents[:0:0]
		for _, p := range n.Parents {
			if present[p] {
				parents = append(parents, p)
			}
		}
		idx := indexOf(lanes, n.Hash)
		if idx < 0 {
			idx = freeLane(&lanes, -1)
			lanes[idx] = lane{hash: n.Hash, color: newColor()}
		}
		row := Row{Lane: idx, Color: lanes[idx].color}

		for j, l := range lanes {
			switch {
			case l.hash == "":
			case l.hash == n.Hash:
				row.Segments = append(row.Segments, Segment{FromLane: j, ToLane: idx, Half: Top, Color: l.color})
				if j != idx {
					lanes[j] = lane{}
				}
			default:
				out.pass(j, i, l.color)
			}
		}

		if len(parents) == 0 {
			lanes[idx] = lane{}
		} else {
			lanes[idx].hash = parents[0]
			row.Segments = append(row.Segments, Segment{FromLane: idx, ToLane: idx, Half: Bottom, Color: lanes[idx].color})
		}
		for _, p := range parents[min(1, len(parents)):] {
			k := indexOf(lanes, p)
			if k < 0 {
				k = freeLane(&lanes, idx)
				lanes[k] = lane{hash: p, color: newColor()}
			}
			row.Segments = append(row.Segments, Segment{FromLane: idx, ToLane: k, Half: Bottom, Color: lanes[k].color})
		}
		lanes = trimLanes(lanes)
		out.Lanes = max(out.Lanes, len(lanes), idx+1)
		out.rows = append(out.rows, row)
	}
	return out
}

func indexOf(lanes []lane, hash string) int {
	for i, l := range lanes {
		if l.hash == hash {
			return i
		}
	}
	return -1
}

// freeLane returns the first empty lane other than skip, growing the
// slice when every lane is taken.
func freeLane(lanes *[]lane, skip int) int {
	for i, l := range *lanes {
		if l.hash == "" && i != skip {
			return i
		}
	}
	*lanes = append(*lanes, lane{})
	return len(*lanes) - 1
}

func trimLanes(lanes []lane) []lane {
	for len(lanes) > 0 && lanes[len(lanes)-1].hash == "" {
		lanes = lanes[:len(lanes)-1]
	}
	return lanes
}
