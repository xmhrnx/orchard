// Package theme holds Orchard's look: palettes, fonts and the shared
// style values the components build on.
package theme

import "github.com/xmhrnx/giode/v2"

// darkPalette is the orchard after dusk: olive-black ground and bone
// text. Controls stay neutral, so every colour on screen says something:
// leaf is in good shape, amber is ready to push, clay is unsaved work,
// rose is waiting to be pulled and red is broken. There is no blue.
var darkPalette = giode.Palette{
	Primary:    "#ECE9DC",
	Secondary:  "#CFCBBA",
	Background: "#10120E",
	Surface:    "#171A14",
	Text:       "#ECE9DC",
	Border:     "#2A2E25",
	OnPrimary:  "#0B0C08",
	Muted:      "#979A8A",
	Accent:     "#E6A94F",
	Success:    "#A3C076",
	Warning:    "#E2885A",
	Danger:     "#EF6A5C",
	Info:       "#DB8FAA",
	// Neighbouring slots stay apart for colour-blind readers. The last
	// is for everything grouped as "other".
	Chart: []giode.Color{"#C98A2B", "#C2557F", "#6F9A45", "#9E5C98", "#CF6238", "#3F9E74", "#6E7164"},
}

// lightPalette is the same orchard at noon, on paper.
var lightPalette = giode.Palette{
	Primary:    "#26291F",
	Secondary:  "#43483A",
	Background: "#F4F2EA",
	Surface:    "#FCFBF6",
	Text:       "#1F2219",
	Border:     "#DAD7C9",
	OnPrimary:  "#FAF8F0",
	Muted:      "#666A59",
	Accent:     "#96600B",
	Success:    "#4F7228",
	Warning:    "#AD4C1F",
	Danger:     "#BF352B",
	Info:       "#A03D66",
	Chart:      []giode.Color{"#B0761A", "#B04572", "#5E8A36", "#8F4E88", "#C2562E", "#2F8A60", "#8C8F80"},
}

// Install registers Orchard's palettes for both modes.
func Install() {
	giode.SetPalette(giode.ModeDark, darkPalette)
	giode.SetPalette(giode.ModeLight, lightPalette)
}

// SetDark switches between the dark and light palettes.
func SetDark(dark bool) {
	if dark {
		giode.SetMode(giode.ModeDark)
	} else {
		giode.SetMode(giode.ModeLight)
	}
}

// IsDark reports whether the dark palette is active.
func IsDark() bool { return giode.CurrentMode() == giode.ModeDark }
