package account

import (
	"context"
	"errors"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"orchard/internal/forge"
	"orchard/ui/env"
)

// AccountDialog connects a CLI login or a manually supplied token.
type AccountDialog struct {
	env        *env.Env
	open       bool
	kind       *segmented.Control
	method     *segmented.Control
	connecting bool
	cancelCLI  context.CancelFunc
	host       *input.Input
	username   *input.Input
	token      *input.Input
	getToken   *giode.ButtonElement
	connect    *giode.ButtonElement
	cancel     *giode.ButtonElement
	dlg        *dialog.Dialog
}

func (d *AccountDialog) handleKindChange(i int) {
	d.host.SetText(forge.DefaultHost(forge.Kinds[i]))
	d.username.SetText("")
	d.method.SetSelected(0)
	d.handleMethodChange(0)
}

func (d *AccountDialog) supportsCLI() bool  { return d.selected().CLI() != "" }
func (d *AccountDialog) useCLI() bool       { return d.supportsCLI() && d.method.Selected() == 0 }
func (d *AccountDialog) showUsername() bool { return !d.useCLI() || d.selected() == forge.GitHub }

func (d *AccountDialog) handleMethodChange(_ int) {
	d.stopCLI()
	d.token.SetText("")
	if d.useCLI() {
		d.connect.Label("Connect with " + d.selected().CLI())
	} else {
		d.connect.Label("Connect")
		d.token.Focus()
	}
}

func (d *AccountDialog) usernameHint() string {
	if d.useCLI() {
		return "Leave blank to use the active GitHub account."
	}
	if d.selected() == forge.Bitbucket {
		return "Enter your Bitbucket username."
	}
	return "Optional"
}

func (d *AccountDialog) cliHint() string {
	cli := d.selected().CLI()
	return "Uses your existing " + d.selected().Title() + " CLI login. To sign in, run " + cli + " auth login."
}

func (d *AccountDialog) handleTokenSubmit(string) { d.submit() }

func (d *AccountDialog) handleGetToken() { d.env.OpenURL(tokenURL(d.selected(), d.host.Text())) }

func (d *AccountDialog) stopCLI() {
	if d.cancelCLI != nil {
		d.cancelCLI()
		d.cancelCLI = nil
	}
}

func (d *AccountDialog) handleCancel() {
	d.stopCLI()
	d.open = false
	d.token.SetText("")
}

// NewAccountDialog creates the dialog. Create it once.
func NewAccountDialog(e *env.Env) *AccountDialog {
	d := &AccountDialog{env: e}
	labels := make([]string, len(forge.Kinds))
	for i, k := range forge.Kinds {
		labels[i] = k.Title()
	}
	d.kind = d.newKind(labels)
	d.kind.Styles(giode.Styles{Width: -1})
	d.bindControls()
	return d
}

// Open shows an empty form.
func (d *AccountDialog) Open() { d.OpenFor("") }

// OpenFor shows the form for a host, guessing its service from the
// name; a self-hosted server is most often GitLab.
func (d *AccountDialog) OpenFor(host string) {
	kind := forge.GitHub
	if host != "" {
		kind = guessKind(host)
	} else {
		host = forge.DefaultHost(kind)
	}
	for i, k := range forge.Kinds {
		if k == kind {
			d.kind.SetSelected(i)
		}
	}
	d.host.SetText(host)
	d.username.SetText("")
	d.method.SetSelected(0)
	d.handleMethodChange(0)
	d.open = true
}

func (d *AccountDialog) selected() forge.Kind { return forge.Kinds[d.kind.Selected()] }

func (d *AccountDialog) submit() {
	if d.connecting {
		return
	}
	token := strings.TrimSpace(d.token.Text())
	if !d.useCLI() && token == "" {
		d.env.Toasts.Show(giode.ToastWarning, "Paste an access token first")
		return
	}
	d.connecting = true
	d.connect.Loading(true)
	if d.useCLI() {
		d.cancelCLI = d.env.WS.AddCLIAccount(d.selected(), d.host.Text(), d.username.Text(), d.connected)
		return
	}
	d.env.WS.AddAccount(d.selected(), d.host.Text(), d.username.Text(), token, d.connected)
}

func (d *AccountDialog) connected(err error) {
	d.cancelCLI = nil
	d.connecting = false
	d.connect.Loading(false)
	if errors.Is(err, context.Canceled) {
		return
	}
	if err != nil {
		d.env.Fail("Connecting", err)
		return
	}
	d.handleCancel()
	d.env.Toasts.Show(giode.ToastSuccess, "Account connected")
}

// Layout draws the dialog.
func (d *AccountDialog) Layout(gtx giode.Context) giode.Dimensions {
	dims := d.dlg.Layout(gtx)
	if !d.open {
		d.stopCLI()
	}
	return dims
}

// guessKind picks the likely service of a host.
func guessKind(host string) forge.Kind {
	h := strings.ToLower(host)
	switch {
	case strings.Contains(h, "github"):
		return forge.GitHub
	case strings.Contains(h, "bitbucket"):
		return forge.Bitbucket
	case strings.Contains(h, "gitea"), strings.Contains(h, "forgejo"), strings.Contains(h, "codeberg"):
		return forge.Gitea
	}
	return forge.GitLab
}
