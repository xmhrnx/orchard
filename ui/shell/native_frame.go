package shell

import "github.com/xmhrnx/giode/v2"

// NativeFrame fits the system's window frame to Orchard's look: light or
// dark with the app's theme, the title bar in the window's own colour,
// and on macOS the content running under a transparent title bar.
func NativeFrame() giode.NativeFrame {
	return giode.NativeFrame{
		Appearance:           giode.FrameAppearanceTheme,
		TitleBar:             "theme.background",
		TitleText:            "theme.text",
		Border:               "theme.background",
		Corners:              giode.FrameCornersRound,
		ContentUnderTitleBar: unifiedTitleBar,
	}
}
