package theme

import "github.com/xmhrnx/giode/v2"

// laneColors colour the commit graph's lanes; they read on both the
// dark and light canvas.
var laneColors = []giode.Color{
	"#D99A3E", "#8FB25F", "#D07C9A", "#D8764C", "#B9AD55",
	"#A97BA3", "#A39E8B", "#B98A58", "#5F9E72", "#E08C7C",
}

// Lane returns the colour of graph lane colour index i.
func Lane(i int) giode.Color { return laneColors[i%len(laneColors)] }
