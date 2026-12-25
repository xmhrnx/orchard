package settings

import (
	"context"

	"github.com/xmhrnx/giode/autoupdate"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"orchard/internal/selfupdate"
	"orchard/internal/store"
	"orchard/ui/env"
)

// Updates lives for the lifetime of the app, even when Settings is closed.
type Updates struct {
	env       *env.Env
	step      *giode.ButtonElement
	shown     autoupdate.Action // the step the button offers
	auto      *toggle.Switch
	installed string
	dev       bool
	ctx       context.Context
	cancel    context.CancelFunc
}

func newUpdates(e *env.Env, current string) *Updates {
	ctx, cancel := context.WithCancel(context.Background())
	u := &Updates{env: e, ctx: ctx, cancel: cancel, installed: "Orchard " + current, dev: current == ""}
	u.bindControls()
	if u.dev {
		u.installed = "Development build"
		u.auto.Disabled(true)
	} else {
		u.auto.SetChecked(e.WS.Settings().CheckForUpdates)
	}
	return u
}

// Start checks for updates now and then, if the user wants that.
func (u *Updates) Start() { selfupdate.Updates.SetEnabled(u.auto.Checked()) }

// Stop ends the checks.
func (u *Updates) Stop() { u.cancel(); selfupdate.Updates.Stop() }

// Check runs from the command palette. A release that is already waiting
// keeps its place, so report that instead of checking again.
func (u *Updates) Check() {
	if u.dev || u.ctx.Err() != nil {
		return
	}
	go func() {
		message, err := selfupdate.Updates.Check(u.ctx)
		u.env.App.Post(func() {
			if u.ctx.Err() != nil {
				return
			}
			kind := giode.ToastInfo
			if err != nil {
				kind = giode.ToastError
			}
			u.env.Toasts.Show(kind, message)
		})
	}()
}

// runStep starts the step on the button, never one that replaced it since.
func (u *Updates) runStep() { selfupdate.Updates.Begin(u.shown) }

func (u *Updates) toggle(enabled bool) {
	err := u.env.WS.UpdateSettings(func(s *store.Settings) { s.CheckForUpdates = enabled })
	u.env.Fail("Saving settings", err)
	if err == nil {
		selfupdate.Updates.SetEnabled(enabled)
	}
}

// Layout draws the update card.
func (u *Updates) Layout(gtx giode.Context) giode.Dimensions {
	state := selfupdate.Updates.Status()
	u.shown = state.Action
	u.step.Label(state.Action.Label()).Loading(state.Busy).Disabled(u.dev || state.Action == autoupdate.Done)
	status := state.Message
	if u.dev {
		status = "Updates are disabled for development builds."
	}
	return u.view(status).Layout(gtx)
}
