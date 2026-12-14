package account

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"orchard/internal/forge"
	"orchard/ui/env"
)

// AccountDialog connects a hosting account with an access token, which
// is verified and then kept in the system's credential store.
type AccountDialog struct {
	env      *env.Env
	open     bool
	kind     *segmented.Control
	host     *input.Input
	username *input.Input
	token    *input.Input
	getToken *giode.ButtonElement
	connect  *giode.ButtonElement
	cancel   *giode.ButtonElement
	dlg      *dialog.Dialog
}

func (d *AccountDialog) handleKindChange(i int) { d.host.SetText(forge.DefaultHost(forge.Kinds[i])) }

func (d *AccountDialog) handleTokenSubmit(string) { d.submit() }

func (d *AccountDialog) handleGetToken() { d.env.OpenURL(tokenURL(d.selected(), d.host.Text())) }

func (d *AccountDialog) handleCancel() { d.open = false }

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
	d.token.SetText("")
	d.connect.Loading(false)
	d.open = true
	d.token.Focus()
}

func (d *AccountDialog) selected() forge.Kind { return forge.Kinds[d.kind.Selected()] }

func (d *AccountDialog) submit() {
	token := strings.TrimSpace(d.token.Text())
	if token == "" {
		d.env.Toasts.Show(giode.ToastWarning, "Paste an access token first")
		return
	}
	d.connect.Loading(true)
	d.env.WS.AddAccount(d.selected(), d.host.Text(), d.username.Text(), token, func(err error) {
		d.connect.Loading(false)
		if err != nil {
			d.env.Fail("Connecting", err)
			return
		}
		d.open = false
		d.env.Toasts.Show(giode.ToastSuccess, "Account connected")
	})
}

// Layout draws the dialog.
func (d *AccountDialog) Layout(gtx giode.Context) giode.Dimensions { return d.dlg.Layout(gtx) }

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
