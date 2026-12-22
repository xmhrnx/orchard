package settings

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
	"orchard/internal/selfupdate"

	"orchard/internal/store"
	"orchard/internal/updates"
	"orchard/ui/env"
)

// Updates lives for the lifetime of the app, even when Settings is closed.
type Updates struct {
	env                 *env.Env
	checker             *updates.Checker
	check, open, update *giode.ButtonElement
	installation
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
			go notification.Notify(e.App, "Orchard update available", tag+" is available. Open Settings in Orchard to update.")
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

func (u *Updates) Start() { selfupdate.SetEnabled(u.auto.Checked()) }

func (u *Updates) Check() {
	if !u.inProgress() {
		u.checker.Check()
	}
}

func (u *Updates) toggle(enabled bool) {
	err := u.env.WS.UpdateSettings(func(s *store.Settings) { s.CheckForUpdates = enabled })
	u.env.Fail("Saving settings", err)
	if err == nil {
		selfupdate.SetEnabled(enabled)
	}
}

func (u *Updates) openRelease() {
	if u.release.Store {
		u.env.Fail("Opening Microsoft Store", updates.OpenStore())
		return
	}
	u.env.OpenURL(u.release.URL())
}

func (u *Updates) finished(r updates.Release, err error, manual bool) {
	if u.inProgress() {
		return
	}
	if err != nil {
		u.status = err.Error()
		if manual {
			u.env.Toasts.Show(giode.ToastError, u.status)
		}
		return
	}
	seen := !u.release.Pending && u.release.Tag == r.Tag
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
	case r.Pending:
		u.status = "Waiting for the Orchard " + r.Tag + " installer. Check again soon."
		if manual {
			u.env.Toasts.Show(giode.ToastInfo, u.status)
		}
		return
	case r.Store:
		u.status = "Check Microsoft Store for Orchard " + r.Tag + "."
	default:
		u.status = "Orchard " + r.Tag + " is available."
		if !r.Available() {
			u.status += " No compatible installer is available yet."
		}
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
	if r.Available() && r.NewerThan(u.current) {
		u.env.Toasts.ShowAction(giode.ToastInfo, u.status, "Update now", func() {
			u.env.Nav.Open(env.PageSettings)
			if u.release == r && !u.inProgress() && !u.checker.Checking() {
				u.download()
			}
		})
	} else if r.Store {
		u.env.Toasts.ShowAction(giode.ToastInfo, u.status, "Open Microsoft Store", u.openRelease)
	} else {
		u.env.Toasts.ShowAction(giode.ToastInfo, u.status, "View release", func() { u.env.OpenURL(r.URL()) })
	}
}

func (u *Updates) Layout(gtx giode.Context) giode.Dimensions {
	checking := u.checker.Checking() && !u.inProgress()
	u.check.Loading(checking).Disabled(u.inProgress())
	status := u.status
	if checking {
		status = "Checking for updates…"
	}
	label := "Update now"
	switch {
	case u.installing:
		label = "Installing…"
	case u.transfer != nil:
		label = "Cancel"
	case u.ready != nil:
		label = updates.InstallLabel
	case u.restart != nil:
		label = "Restart now"
	}
	u.update.Label(label).Loading(u.installing)
	if u.release.Store {
		u.open.Label("Open Microsoft Store")
	}
	canUpdate := u.release.Available() && u.release.NewerThan(u.current)
	return u.view(status, !checking && canUpdate, !checking && !canUpdate && !u.release.Pending && u.release.Tag != "").Layout(gtx)
}
