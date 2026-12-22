package settings

import (
	"path/filepath"
	"testing"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toaster"

	"orchard/internal/core"
	"orchard/internal/store"
	"orchard/ui/env"
)

func testUpdates(t *testing.T, st *store.Store, version string) *Updates {
	t.Helper()
	ws, err := core.New(nil, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ws.Close)
	u := newUpdates(&env.Env{WS: ws, App: &giode.App{}, Toasts: toaster.New()}, version)
	t.Cleanup(u.Stop)
	return u
}

func TestUpdatePreferenceAcrossRestarts(t *testing.T) {
	st := store.OpenAt(filepath.Join(t.TempDir(), "state.json"))
	first := testUpdates(t, st, "1.0.0")
	if !first.auto.Checked() {
		t.Fatal("automatic checks should be on by default")
	}
	first.auto.Toggle()
	first.Start()
	if first.checking {
		t.Fatal("started a network request after opting out")
	}
	off := testUpdates(t, st, "1.0.0")
	if off.auto.Checked() {
		t.Fatal("opt out lost on restart")
	}
	if err := first.env.WS.UpdateSettings(func(s *store.Settings) { s.CheckForUpdates = true }); err != nil {
		t.Fatal(err)
	}
	u := testUpdates(t, st, "1.0.0")
	if !u.auto.Checked() {
		t.Fatal("lost saved preference")
	}
	u.Stop()
	u.Check()
	if u.checking {
		t.Fatal("started a check after shutdown")
	}
}
