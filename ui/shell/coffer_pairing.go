package shell

import (
	"context"
	"strings"

	"orchard/internal/core"
)

func (c *CofferConnection) submit() {
	if !c.open || c.field == nil || c.changing || c.checking {
		return
	}
	code := strings.TrimSpace(c.field.Text())
	if code == "" {
		return
	}
	c.field.SetText("")
	c.newField()
	c.changing = true
	if c.stopPoll != nil {
		c.stopPoll()
	}
	svc := c.env.WS.Coffer()
	core.Query(c.env.WS, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, svc.Pair(ctx, code)
	}, func(_ struct{}, err error) {
		c.changing, c.checked = false, false
		if err != nil {
			c.env.Fail("Connecting Coffer", err)
		}
		c.check()
	})
}

func (c *CofferConnection) disconnect() {
	if c.changing || c.checking {
		return
	}
	c.confirm.Ask("Forget Coffer connection?", "Orchard will remove its saved token for all projects. To revoke the token at the source, disconnect Orchard in Coffer too.", "Forget", false, func() {
		if c.changing || c.checking {
			return
		}
		c.changing = true
		if c.stopPoll != nil {
			c.stopPoll()
		}
		svc := c.env.WS.Coffer()
		core.Query(c.env.WS, func(context.Context) (struct{}, error) { return struct{}{}, svc.Forget() }, func(_ struct{}, err error) {
			c.changing, c.checked = false, false
			c.env.Fail("Forgetting Coffer", err)
			c.check()
		})
	})
}
