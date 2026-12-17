// Package theme holds Orchard's look: palettes, fonts and the shared
// style values the components build on.
package theme

import "github.com/xmhrnx/giode/v2"

// darkPalette is "night orchard": warm charcoal surfaces and honey,
// the colour of the fruit on the icon. Success is a soft blue, not
// green, which also reads well for colour-blind people.
var darkPalette = giode.Palette{
	Primary:    "#E8A33D",
	Secondary:  "#F2BC62",
	Background: "#0D0C0B",
	Surface:    "#161513",
	Text:       "#ECEAE6",
	Border:     "#2A2825",
	OnPrimary:  "#1A1206",
	Muted:      "#9A958D",
	Accent:     "#E0B871",
	Success:    "#7AA7F0",
	Warning:    "#F08452",
	Danger:     "#F06A6A",
	Info:       "#A792F5",
	// Chart series: honey, blue, violet, coral, rose, sky, sand, stone.
	Chart: []giode.Color{"#E8A33D", "#7AA7F0", "#A792F5", "#F08452", "#F472B6", "#5EC8E5", "#E0B871", "#B8B2A8"},
}

// lightPalette is "morning orchard": parchment and deep honey.
var lightPalette = giode.Palette{
	Primary:    "#B97814",
	Secondary:  "#CF8E26",
	Background: "#F5F3EF",
	Surface:    "#FFFFFF",
	Text:       "#1C1915",
	Border:     "#DDD8CF",
	OnPrimary:  "#FFFFFF",
	Muted:      "#6F6A62",
	Accent:     "#A8761F",
	Success:    "#2F6FD6",
	Warning:    "#D2601E",
	Danger:     "#D23C3C",
	Info:       "#7C5CD6",
	Chart:      []giode.Color{"#B97814", "#3B6FD0", "#7C5CD6", "#D2601E", "#C0397A", "#1E8FB0", "#A8761F", "#6E6A63"},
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
