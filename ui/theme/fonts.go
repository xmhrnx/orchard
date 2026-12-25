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
	Sans  = "Inter"
	Mono  = "JetBrains Mono"
	Title = "Bricolage Grotesque"
)

// LoadFonts registers the bundled faces. Each one parsed costs over a
// megabyte for as long as the app runs, so text is set in two weights of
// Inter, one of JetBrains Mono, and one of Bricolage Grotesque for titles.
func LoadFonts() error {
	// Register only Orchard's faces. RegisterFont would append them to the
	// complete Go font collection, keeping both sets parsed for the window.
	var faces []font.FontFace
	for _, name := range []string{
		"Inter-Regular.ttf", "Inter-SemiBold.ttf", "JetBrainsMono-Regular.ttf", "BricolageGrotesque-SemiBold.ttf",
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
