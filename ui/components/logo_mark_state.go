package components

import (
	"bytes"
	"image"
	"image/png"
	"sync"

	"github.com/xmhrnx/giode/v2"

	"orchard/assets"
)

var (
	logoOnce sync.Once
	logoImg  image.Image
)

// LogoMark is the app icon at size dp: a ring for the O and
// for a commit, with the newest one set into it.
func LogoMark(size int) giode.Element {
	logoOnce.Do(func() {
		if img, err := png.Decode(bytes.NewReader(assets.Logo)); err == nil {
			logoImg = img
		}
	})
	if logoImg == nil {
		return logoMarkGlyph(size)
	}
	return logoMarkView(size)
}
