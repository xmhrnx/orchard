package account

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
)

// Screen lists the connected hosting accounts.
type Screen struct {
	env     *env.Env
	dialog  *AccountDialog
	confirm *components.ConfirmDialog
	add     *giode.ButtonElement
	first   *giode.ButtonElement
}

// New creates the page. Create it once.
func New(e *env.Env) *Screen {
	s := &Screen{env: e, dialog: NewAccountDialog(e), confirm: confirm()}
	s.bindControls()
	return s
}

// ConnectFor opens the connect dialog for a host that refused git.
func (s *Screen) ConnectFor(host string) { s.dialog.OpenFor(host) }

func (s *Screen) remove(acc forge.Account) {
	message := "The token is deleted from this computer."
	if acc.UseCLI {
		message = "You stay signed in to " + acc.Kind.CLI() + ". Orchard will skip this account until you reconnect it manually."
	}
	s.confirm.Ask("Disconnect "+acc.Username+"?", message+" Repositories you cloned stay where they are.", "Disconnect", true, func() {
		giode.AfterLayout(func() { s.env.Fail("Disconnecting", s.env.WS.RemoveAccount(acc.ID)) })
	})
}

// Layout draws the page.
func (s *Screen) Layout(gtx giode.Context) giode.Dimensions {
	var body giode.Element
	accounts := s.env.WS.Accounts()
	if len(accounts) == 0 {
		body = s.noAccountsConnected()
	} else {
		cards := make([]giode.Element, len(accounts))
		for i, a := range accounts {
			cards[i] = s.cards(a)
		}
		body = accountList(cards)
	}
	return s.view(body).Layout(gtx)
}
