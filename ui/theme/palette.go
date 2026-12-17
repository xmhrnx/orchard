// Package theme holds Orchard's look: palettes, fonts and the shared
// style values the components build on.
package theme

import "github.com/xmhrnx/giode/v2"

// Both themes use the icon's honey accent and blue for success.
var darkPalette = giode.Palette{
	Primary:    "#F2B85D",
	Secondary:  "#F2BC62",
	Background: "#141519",
	Surface:    "#212328",
	Text:       "#F2F3F5",
	Border:     "#33363D",
	OnPrimary:  "#1A1206",
	Muted:      "#A6ABB5",
	Accent:     "#E0B871",
	Success:    "#7AA7F0",
	Warning:    "#F08452",
	Danger:     "#F06A6A",
	Info:       "#A792F5",
	Custom: map[string]giode.Color{
		"field":   "#2A2D34",
		"active":  "#40444E",
		"shadow":  "#00000085",
		"lift":    "#000000B0",
		"overlay": "#000000CC",
	},
	// Chart series: honey, blue, violet, coral, rose, sky, sand, stone.
	Chart: []giode.Color{"#F2B85D", "#7AA7F0", "#A792F5", "#F08452", "#F472B6", "#5EC8E5", "#E0B871", "#B8B2A8"},
}

// The light palette pairs white surfaces with deep honey.
var lightPalette = giode.Palette{
	Primary:    "#995C09",
	Secondary:  "#CF8E26",
	Background: "#F2F4F7",
	Surface:    "#FFFFFF",
	Text:       "#202329",
	Border:     "#E3E6EB",
	OnPrimary:  "#FFFFFF",
	Muted:      "#636B79",
	Accent:     "#91590B",
	Success:    "#2F6FD6",
	Warning:    "#D2601E",
	Danger:     "#D23C3C",
	Info:       "#7C5CD6",
	Custom: map[string]giode.Color{
		"field":   "#E5E9EF",
		"active":  "#FFFFFF",
		"shadow":  "#13244038",
		"lift":    "#13244055",
		"overlay": "#101A3566",
	},
	Chart: []giode.Color{"#995C09", "#3B6FD0", "#7C5CD6", "#D2601E", "#C0397A", "#1E8FB0", "#91590B", "#6E6A63"},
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
