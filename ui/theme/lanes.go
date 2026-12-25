package theme

import "github.com/xmhrnx/giode/v2"

// laneColors colour the commit graph's lanes; they read on both the
// dark and light canvas.
var laneColors = []giode.Color{
	"#D99A3E", "#A9B0C0", "#D07C9A", "#D8764C", "#D6C06A",
	"#A97BA3", "#7F879A", "#B98A58", "#C79AD0", "#E08C7C",
}

// Lane returns the colour of graph lane colour index i.
func Lane(i int) giode.Color { return laneColors[i%len(laneColors)] }
