package screens

import (
	"image/color"
	"testing"

	"orchard/internal/coffer"
	"orchard/ui/env"
)

func TestCofferControlTracksVerifiedConnection(t *testing.T) {
	e := &env.Env{}
	c := NewCofferConnection(e)
	e.CofferConnected = c.Connected
	if e.CanSignWithCoffer() {
		t.Fatal("signed build available before connection is verified")
	}
	c.checked = true
	if !e.CanSignWithCoffer() {
		t.Fatal("signed build unavailable after verification")
	}
	c.checking = true
	if !e.CanSignWithCoffer() {
		t.Fatal("a routine background probe briefly hid signed build")
	}
	c.err = coffer.ErrOffline
	if e.CanSignWithCoffer() {
		t.Fatal("signed build available with Coffer offline")
	}
	c.err, c.changing = nil, true
	if e.CanSignWithCoffer() {
		t.Fatal("signed build available while replacing the saved connection")
	}
	if c.icon == nil || c.mutedIcon == nil || c.icon.Bounds() != c.mutedIcon.Bounds() {
		t.Fatal("Coffer marks are missing or differ in size")
	}
	var colorful bool
	for y := range c.icon.Bounds().Dy() {
		for x := range c.icon.Bounds().Dx() {
			original := color.NRGBAModel.Convert(c.icon.At(x, y)).(color.NRGBA)
			inactive := color.NRGBAModel.Convert(c.mutedIcon.At(x, y)).(color.NRGBA)
			if original.A != inactive.A || inactive.R != inactive.G || inactive.G != inactive.B {
				t.Fatal("the inactive mark must be grayscale and preserve transparency")
			}
			colorful = colorful || original.R != original.B
		}
	}
	if !colorful {
		t.Fatal("the connected mark lost the original colors")
	}
}
