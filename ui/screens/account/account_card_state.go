package account

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/ui/components"
)

// AccountCard is a connected account with its service and a way to
// disconnect it.
type AccountCard struct {
	acc    forge.Account
	remove *components.IconAction
}

// AccountCardFor returns the card of an account, keeping its state.
func AccountCardFor(acc forge.Account, onRemove func(forge.Account)) *AccountCard {
	c := giode.Keyed("account-card", acc.ID, func() *AccountCard {
		card := &AccountCard{acc: acc}
		card.remove = remove(func() { onRemove(card.acc) })
		return card
	})
	c.acc = acc
	return c
}

func (c *AccountCard) sourceLabel() string {
	title := c.acc.Kind.Title()
	if c.acc.UseCLI {
		return title + " CLI"
	}
	return title
}

// Layout draws the card.
func (c *AccountCard) Layout(gtx giode.Context) giode.Dimensions {
	tint := giode.Color(kindTint(c.acc.Kind))
	return c.view(tint).Layout(gtx)
}
