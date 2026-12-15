// Package assets embeds Orchard's fonts, glyphs and brand images.
package assets

import "embed"

// Logo is the runtime window and sidebar icon. Packaging uses icon.png.
//
//go:embed brand/icon-256.png
var Logo []byte

// Icons holds the UI glyphs as SVG files under "icons".
//
//go:embed icons
var Icons embed.FS

// Fonts holds the bundled typefaces under "fonts".
//
//go:embed fonts/*.ttf
var Fonts embed.FS

// CofferIcon is the Coffer app mark used by the connection control.
//
//go:embed brand/coffer.png
var CofferIcon []byte

// CofferMutedIcon is the desaturated Coffer app mark for an inactive connection.
//
//go:embed brand/coffer-muted.png
var CofferMutedIcon []byte
