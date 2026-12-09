package theme

import "github.com/xmhrnx/giode/v2"

// laneColors colour the commit graph's lanes; they read on both the
// dark and light canvas.
var laneColors = []giode.Color{
	"#E8A33D", "#6FA0F2", "#B79CF7", "#F07B6E", "#F28FC5",
	"#5BC2E7", "#D9B36C", "#F59E5B", "#9AA6F8", "#E58FA8",
}

// Lane returns the colour of graph lane colour index i.
func Lane(i int) giode.Color { return laneColors[i%len(laneColors)] }
