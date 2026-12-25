// Package theme holds Orchard's look: palettes, fonts and the shared
// style values the components build on.
package theme

import "github.com/xmhrnx/giode/v2"

// darkPalette is black with very dark blue panels. Controls stay neutral,
// so every colour on screen says something: amber is ready to push, clay
// is unsaved work, rose is waiting to be pulled and red is broken. What
// is in good shape stays grey.
var darkPalette = giode.Palette{
	Primary:    "#E8EAF0",
	Secondary:  "#16224A",
	Background: "#040507",
	Surface:    "#0A0D16",
	Text:       "#E8EAF0",
	Border:     "#1C2232",
	OnPrimary:  "#040507",
	Muted:      "#8D93A3",
	Accent:     "#E6A94F",
	Success:    "#B4BBCB",
	Warning:    "#E2885A",
	Danger:     "#EF6A5C",
	Info:       "#DB8FAA",
	// Neighbouring slots stay apart for colour-blind readers. The last
	// is for everything grouped as "other".
	Chart: []giode.Color{"#C98A2B", "#C2557F", "#A8903C", "#8B6FC4", "#CF6238", "#A05AA8", "#666C7C"},
}

// lightPalette is the same scheme on white.
var lightPalette = giode.Palette{
	Primary:    "#141B2E",
	Secondary:  "#16224A",
	Background: "#F4F5F8",
	Surface:    "#FFFFFF",
	Text:       "#12151D",
	Border:     "#D8DBE3",
	OnPrimary:  "#FFFFFF",
	Muted:      "#5D6372",
	Accent:     "#96600B",
	Success:    "#474E5F",
	Warning:    "#AD4C1F",
	Danger:     "#BF352B",
	Info:       "#A03D66",
	Chart:      []giode.Color{"#B0761A", "#B04572", "#94791A", "#6F55B0", "#C2562E", "#8F4E98", "#868C9A"},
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
