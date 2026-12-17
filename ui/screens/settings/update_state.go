package settings

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"orchard/internal/store"
	"orchard/internal/updates"
	"orchard/ui/env"
)

// Updates lives for the lifetime of the app, even when Settings is closed.
type Updates struct {
	env                        *env.Env
	checker                    *updates.Checker
	check, open                *giode.ButtonElement
	auto                       *toggle.Switch
	current, installed, status string
	desktop                    func(string)
	release                    updates.Release
}

func newUpdates(e *env.Env, current string) *Updates {
	u := &Updates{
		env: e, current: current,
		installed: "Orchard " + current,
		status:    "Check for a newer stable release on GitHub.",
		desktop: func(tag string) {
			// The in-app action remains available if system alerts are disabled.
			go notification.Notify(e.App, "Orchard update available", tag+" is available. Open Settings in Orchard to view the release.")
		},
	}
	u.checker = updates.New(e.App.Post, u.finished)
	u.bindControls()
	if updates.Known(current) {
		u.auto.SetChecked(e.WS.Settings().CheckForUpdates)
	} else {
		u.installed = "Development build"
		u.status = "Check the latest release manually. This build has no comparable version."
		u.auto.Disabled(true)
	}
	return u
}

func (u *Updates) Start() { u.checker.SetAutomatic(u.auto.Checked()) }
func (u *Updates) Stop()  { u.checker.Stop() }
func (u *Updates) Check() { u.checker.Check() }

func (u *Updates) toggle(enabled bool) {
	err := u.env.WS.UpdateSettings(func(s *store.Settings) { s.CheckForUpdates = enabled })
	u.env.Fail("Saving settings", err)
	u.checker.SetAutomatic(enabled)
}

func (u *Updates) openRelease() { u.env.OpenURL(u.release.URL()) }

func (u *Updates) finished(r updates.Release, err error, manual bool) {
	if err != nil {
		u.status = err.Error()
		if manual {
			u.env.Toasts.Show(giode.ToastError, u.status)
		}
		return
	}
	seen := u.release.Tag == r.Tag
	u.release = r
	switch {
	case !updates.Known(u.current):
		u.status = "Latest stable release on GitHub is " + r.Tag + "."
	case !r.NewerThan(u.current):
		u.release = updates.Release{}
		u.status = "Orchard is up to date."
		if manual {
			u.env.Toasts.Show(giode.ToastSuccess, u.status)
		}
		return
	default:
		u.status = "Orchard " + r.Tag + " is available."
	}
	// Repeat manual results on demand. Remember automatic alerts across
	// restarts, even if the user first saw the release in a manual check.
	if u.auto.Checked() {
		if u.env.WS.Settings().LastUpdateNotified != r.Tag {
			err := u.env.WS.UpdateSettings(func(s *store.Settings) { s.LastUpdateNotified = r.Tag })
			u.env.Fail("Saving update notification", err)
		} else {
			seen = true
		}
	}
	if !manual {
		if seen {
			return
		}
		if !u.env.App.Focused() {
			u.desktop(r.Tag)
		}
	}
	u.env.Toasts.ShowAction(giode.ToastInfo, u.status, "View release", func() { u.env.OpenURL(r.URL()) })
}

func (u *Updates) Layout(gtx giode.Context) giode.Dimensions {
	checking := u.checker.Checking()
	u.check.Loading(checking)
	status := u.status
	if checking {
		status = "Checking for updates…"
	}
	return u.view(status, !checking && u.release.Tag != "").Layout(gtx)
}
