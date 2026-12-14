package shell

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/assets"
	"orchard/internal/coffer"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// CofferConnection is global, independent of the selected repository.
type CofferConnection struct {
	env                                *env.Env
	open, checking, changing, checked  bool
	err                                error
	field                              *input.Input
	dialog                             *dialog.Dialog
	badge                              *giode.PressableElement
	icon, mutedIcon                    image.Image
	pair, refresh, forget, closeButton *giode.ButtonElement
	stopPoll                           context.CancelFunc
	stopped                            bool
	confirm                            *components.ConfirmDialog
}

func (c *CofferConnection) handleBadge(giode.ClickEvent) { c.Open() }

func NewCofferConnection(e *env.Env) *CofferConnection {
	c := &CofferConnection{env: e}
	c.icon, _ = png.Decode(bytes.NewReader(assets.CofferIcon))
	c.mutedIcon, _ = png.Decode(bytes.NewReader(assets.CofferMutedIcon))
	c.bindControls()
	return c
}

func (c *CofferConnection) Open() {
	c.open = true
	c.newField()
	c.check()
}

func (c *CofferConnection) handleFieldSubmit(string) { c.submit() }

func (c *CofferConnection) newField() {
	c.field = c.pairingField()
}

func (c *CofferConnection) close() {
	c.open = false
	if c.field != nil {
		c.field.SetText("")
		c.field = nil
	}
}

func (c *CofferConnection) Layout(gtx giode.Context) giode.Dimensions {
	if !c.open {
		c.close()
	}
	return c.view().Layout(gtx)
}

func (c *CofferConnection) content() giode.Element {
	if c.field == nil {
		return cofferDialogContentBox()
	}
	label, detail := c.status()
	c.pair.Disabled(c.changing || c.checking)
	c.refresh.Loading(c.checking).Disabled(c.checking || c.changing)
	c.forget.Disabled(c.checking || c.changing || errors.Is(c.err, coffer.ErrUnpaired))
	return c.contentView(label, detail)
}

func (c *CofferConnection) Badge() giode.Element {
	label, _ := c.status()
	return c.badge.Label("Coffer: " + label)
}

func (c *CofferConnection) badgeContent(ps giode.PressState) giode.Element {
	status, _ := c.status()
	fg, statusColor, bg := theme.Muted, theme.Muted, theme.Sunken
	mark := c.mutedIcon
	if c.Connected() {
		if theme.IsDark() {
			statusColor = "#83D8A1"
		} else {
			statusColor = "#20623B"
		}
		fg, mark = theme.Text, c.icon
	}
	if ps.Hovered || ps.Pressed {
		bg = theme.Hover
	}
	subtitle := strings.ToUpper(status[:1]) + status[1:]
	if errors.Is(c.err, coffer.ErrUnpaired) && !c.changing {
		subtitle = "Connect Coffer"
	}
	return connectionBadge(bg, mark, fg, statusColor, subtitle)
}
