package screens

import (
	"context"
	"image/color"
	"testing"
	"testing/synctest"
	"time"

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

func TestCofferPollingOnlyWakesUIOnTransitions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		results := []error{nil, nil, coffer.ErrOffline, coffer.ErrOffline, nil, coffer.ErrUnpaired}
		var updates []error
		pollCoffer(t.Context(), func(context.Context) error {
			if len(results) == 0 {
				t.Fatal("continued polling after unpairing")
			}
			err := results[0]
			results = results[1:]
			return err
		}, func(err error) { updates = append(updates, err) })
		if len(updates) != 4 || updates[0] != nil || updates[1] != coffer.ErrOffline || updates[2] != nil || updates[3] != coffer.ErrUnpaired {
			t.Fatalf("updates = %v", updates)
		}
	})
}

func TestCofferPollingStopsDuringCheck(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(time.Second, cancel)
		pollCoffer(ctx, func(probe context.Context) error {
			<-probe.Done()
			return probe.Err()
		}, func(error) { t.Fatal("posted cancelled check") })
	})
}
