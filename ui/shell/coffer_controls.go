package shell

import (
	"bytes"
	"context"
	"image"
	"image/png"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/tooltip"

	"orchard/assets"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// CofferConnection is global, independent of the selected repository.
type CofferConnection struct {
	env                     *env.Env
	open, checking, checked bool
	err                     error
	dialog                  *dialog.Dialog
	badge                   *giode.PressableElement
	badgeTip                *tooltip.Tooltip
	icon, mutedIcon         image.Image
	refresh, closeButton    *giode.ButtonElement
	stopPoll                context.CancelFunc
	stopped                 bool
}

func (c *CofferConnection) handleBadge(giode.ClickEvent) { c.Open() }

// NewCofferConnection creates the connection. Create it once.
func NewCofferConnection(e *env.Env) *CofferConnection {
	c := &CofferConnection{env: e}
	c.icon, _ = png.Decode(bytes.NewReader(assets.CofferIcon))
	c.mutedIcon, _ = png.Decode(bytes.NewReader(assets.CofferMutedIcon))
	c.bindControls()
	c.badgeTip = giode.Tooltip(c.badge, "Coffer")
	return c
}

// Open shows the connection's dialog.
func (c *CofferConnection) Open() {
	c.open = true
	c.check()
}

func (c *CofferConnection) close() { c.open = false }

// Layout draws the dialog while it is open.
func (c *CofferConnection) Layout(gtx giode.Context) giode.Dimensions {
	return c.dialog.Layout(gtx)
}

func (c *CofferConnection) content() giode.Element {
	label, detail := c.status()
	c.refresh.Loading(c.checking).Disabled(c.checking)
	return c.contentView(label, detail)
}

// Badge is the button showing whether Coffer answers.
func (c *CofferConnection) Badge() giode.Element {
	label, _ := c.status()
	label = "Coffer: " + label
	c.badge.Label(label)
	c.badgeTip.SetContent(label)
	return c.badgeTip
}

func (c *CofferConnection) badgeContent(ps giode.PressState) giode.Element {
	mark, bg := c.mutedIcon, giode.Color("transparent")
	if c.Connected() {
		mark = c.icon
	}
	if ps.Hovered || ps.Pressed {
		bg = theme.Hover
	}
	return connectionBadge(bg, mark)
}
