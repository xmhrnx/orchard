package theme

import (
	"io/fs"

	"gioui.org/font"
	"gioui.org/font/opentype"

	"github.com/xmhrnx/giode/v2"

	"orchard/assets"
)

// Font families registered by LoadFonts.
const (
	Sans = "Inter"
	Mono = "JetBrains Mono"
)

// LoadFonts registers the bundled Inter and JetBrains Mono faces.
func LoadFonts() error {
	// Register only Orchard's faces. RegisterFont would append them to the
	// complete Go font collection, keeping both sets parsed for the window.
	var faces []font.FontFace
	for _, name := range []string{
		"Inter-Regular.ttf", "Inter-Medium.ttf", "Inter-SemiBold.ttf", "Inter-Bold.ttf",
		"JetBrainsMono-Regular.ttf", "JetBrainsMono-Medium.ttf",
	} {
		data, err := fs.ReadFile(assets.Fonts, "fonts/"+name)
		if err != nil {
			return err
		}
		parsed, err := opentype.ParseCollection(data)
		if err != nil {
			return err
		}
		faces = append(faces, parsed...)
	}
	giode.RegisterFonts(faces)
	return nil
}

// LoadIcons registers the UI glyphs by file name ("icons/pull.svg" is
// "pull").
func LoadIcons() error {
	return giode.RegisterIconsFS(assets.Icons, "icons")
}
