package settings

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toaster"

	"orchard/internal/core"
	"orchard/internal/store"
	"orchard/internal/updates"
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
	u.desktop = func(tag string) { t.Fatalf("unexpected system alert for %s", tag) }
	return u
}

func TestUpdateAlertsAcrossRestarts(t *testing.T) {
	st := store.OpenAt(filepath.Join(t.TempDir(), "state.json"))
	first := testUpdates(t, st, "1.0.0")
	if !first.auto.Checked() {
		t.Fatal("automatic checks should be on by default")
	}
	first.auto.Toggle()
	first.Start()
	if first.checker.Checking() {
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
	var alerts int
	u.desktop = func(tag string) { alerts++ }
	r := updates.Release{Tag: "v1.1.0"}
	u.finished(updates.Release{Tag: r.Tag, Pending: true}, nil, false)
	if u.env.WS.Settings().LastUpdateNotified != "" || alerts != 0 {
		t.Fatal("notified before the package was available")
	}
	u.finished(r, nil, false)
	u.finished(r, nil, false)
	u.finished(r, nil, true)
	if alerts != 1 || u.release != r {
		t.Fatalf("alerts=%d, release=%+v", alerts, u.release)
	}
	again := testUpdates(t, st, "1.0.0")
	again.finished(r, nil, false)
	if again.release != r {
		t.Fatal("release link disappeared after restart")
	}
	again.finished(updates.Release{}, errors.New("offline"), false)
	if again.release != r {
		t.Fatal("network error lost the previous release")
	}
	again.finished(updates.Release{Tag: "v1.0.0"}, nil, true)
	if again.release.Tag != "" {
		t.Fatal("stale release link")
	}
}

func TestManualUpdateResults(t *testing.T) {
	st := store.OpenAt(filepath.Join(t.TempDir(), "state.json"))
	r := updates.Release{Tag: "v1.2.3"}
	u := testUpdates(t, st, "1.0.0")
	u.finished(r, nil, true)
	u.auto.SetChecked(true)
	u.finished(r, nil, false)
	dev := testUpdates(t, st, "")
	dev.Start()
	if dev.checker.Checking() {
		t.Fatal("development build started automatic check")
	}
	dev.finished(r, nil, true)
	if dev.release != r || dev.status == u.status {
		t.Fatal("development build should report the latest release without claiming it is newer")
	}
}
