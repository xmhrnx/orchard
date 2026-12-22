package settings

import (
	"context"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
	"orchard/internal/selfupdate"

	"orchard/internal/store"
	"orchard/ui/env"
)

// Updates lives for the lifetime of the app, even when Settings is closed.
type Updates struct {
	env               *env.Env
	check             *giode.ButtonElement
	auto              *toggle.Switch
	installed, status string
	ctx               context.Context
	cancel            context.CancelFunc
	checking          bool
}

func newUpdates(e *env.Env, current string) *Updates {
	ctx, cancel := context.WithCancel(context.Background())
	u := &Updates{env: e, ctx: ctx, cancel: cancel, installed: "Orchard " + current, status: "Check for a newer stable release on GitHub."}
	u.bindControls()
	if current == "" {
		u.installed = "Development build"
		u.status = "Updates are disabled for development builds."
		u.auto.Disabled(true)
		u.check.Disabled(true)
	} else {
		u.auto.SetChecked(e.WS.Settings().CheckForUpdates)
	}
	return u
}

func (u *Updates) Start() { selfupdate.Updates.SetEnabled(u.auto.Checked()) }
func (u *Updates) Stop()  { u.cancel(); selfupdate.Updates.Stop() }

func (u *Updates) Check() {
	if u.checking || u.ctx.Err() != nil {
		return
	}
	u.checking = true
	u.status = "Checking for updates…"
	go func() {
		message, err := selfupdate.Updates.Check(u.ctx)
		u.env.App.Post(func() {
			if u.ctx.Err() != nil {
				return
			}
			u.checking = false
			u.status = message
			if err != nil {
				u.env.Toasts.Show(giode.ToastError, message)
			} else {
				u.env.Toasts.Show(giode.ToastInfo, message)
			}
		})
	}()
}

func (u *Updates) toggle(enabled bool) {
	err := u.env.WS.UpdateSettings(func(s *store.Settings) { s.CheckForUpdates = enabled })
	u.env.Fail("Saving settings", err)
	if err == nil {
		selfupdate.Updates.SetEnabled(enabled)
	}
}

func (u *Updates) Layout(gtx giode.Context) giode.Dimensions {
	u.check.Loading(u.checking)
	return u.view().Layout(gtx)
}
