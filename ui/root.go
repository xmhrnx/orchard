// Package ui is Orchard's interface: the root view wiring the window
// frame, sidebar, screens and overlays together.
package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"orchard/internal/core"
	"orchard/internal/tasks"
	"orchard/ui/env"
	"orchard/ui/screens/account"
	"orchard/ui/screens/clone"
	"orchard/ui/screens/overview"
	"orchard/ui/screens/repository"
	"orchard/ui/screens/settings"
	"orchard/ui/shell"
)

// Root owns every screen and the chrome around them.
type Root struct {
	env      *env.Env
	bar      *shell.WindowBar
	sidebar  *shell.Sidebar
	palette  *shell.CommandPalette
	repos    *overview.Screen
	repo     *repository.Screen
	clone    *clone.Screen
	accounts *account.Screen
	settings *settings.Screen
	stage    *giode.TransitionElement
	coffer   *shell.CofferConnection
}

// New builds the interface for a workspace.
func New(app *giode.App, ws *core.Workspace, runner *tasks.Runner) *Root {
	e := &env.Env{
		App:    app,
		WS:     ws,
		Tasks:  runner,
		Nav:    &env.Navigator{},
		Toasts: appToasts(),
	}
	r := &Root{env: e}
	r.bar = shell.NewWindowBar(app)
	r.coffer = shell.NewCofferConnection(e)
	e.OpenCoffer = r.coffer.Open
	e.CofferConnected = r.coffer.Connected
	r.sidebar = shell.NewSidebar(e, r.openPalette, r.toggleTheme, r.coffer.Badge)
	r.palette = shell.NewCommandPalette(r.commands)
	r.repos = overview.New(e)
	r.repo = repository.New(e)
	r.clone = clone.New(e)
	r.accounts = account.New(e)
	r.settings = settings.New(e, r.applyTheme)
	r.stage = r.newStage()
	e.Nav.OnChange(r.navigated)
	e.ConnectHost = func(host string) {
		e.Nav.Open(env.PageAccounts)
		r.accounts.ConnectFor(host)
	}
	return r
}

func (r *Root) StartCoffer() { r.coffer.Start() }

func (r *Root) StopCoffer() { r.coffer.Stop() }

// Env exposes the shared environment, for the app's startup wiring.
func (r *Root) Env() *env.Env { return r.env }

func (r *Root) layoutPage(gtx giode.Context) giode.Dimensions {
	return r.page().Layout(gtx)
}

// View is the frame's root element.
func (r *Root) View() giode.Element {
	r.shortcuts()
	r.bar.SetTitle(r.title())
	return r
}

func (r *Root) Layout(gtx giode.Context) giode.Dimensions {
	r.pointerFocus(gtx)
	defer elements.RegisterOverlay(r.listenForClicks)
	return r.view().Layout(gtx)
}
