package shell

import (
	"context"
	"errors"
	"time"

	"orchard/internal/coffer"
)

func (c *CofferConnection) Start() { c.check() }

func (c *CofferConnection) Stop() {
	c.stopped = true
	if c.stopPoll != nil {
		c.stopPoll()
	}
}

// Connected reports a verified pairing, not merely a saved token. A
// routine refresh retains the last verified state until the probe returns.
func (c *CofferConnection) Connected() bool {
	return c.checked && !c.changing && c.err == nil
}

func (c *CofferConnection) status() (string, string) {
	switch {
	case c.changing:
		return "updating…", "Updating the saved connection."
	case c.checking && !c.checked:
		return "checking…", "Checking the local Coffer connection."
	case !c.checked:
		return "checking…", "Checking the local Coffer connection."
	case c.err == nil:
		return "connected", "Coffer accepted Orchard’s token. This connection works for all matched apps."
	case errors.Is(c.err, coffer.ErrUnpaired):
		return "not paired", "Pair once in Coffer’s Settings. No project needs its own connection."
	case errors.Is(c.err, coffer.ErrRevoked):
		return "pair again", c.err.Error()
	case errors.Is(c.err, coffer.ErrOffline):
		return "unavailable", c.err.Error()
	default:
		return "not verified", c.err.Error()
	}
}

func (c *CofferConnection) check() {
	if c.stopped || c.changing || c.checking {
		return
	}
	if c.stopPoll != nil {
		c.stopPoll()
	}
	c.checking = true
	ctx, cancel := context.WithCancel(context.Background())
	c.stopPoll = cancel
	go pollCoffer(ctx, c.env.WS.Coffer().Check, func(err error) {
		c.env.App.Post(func() {
			if ctx.Err() != nil || c.changing {
				return
			}
			c.checking, c.checked, c.err = false, true, err
		})
	})
}

// pollCoffer verifies the pairing in the background. Only the initial result
// and transitions need a UI frame. Pairing and opening the dialog restart it.
func pollCoffer(ctx context.Context, check func(context.Context) error, notify func(error)) {
	var previous error
	for first := true; ctx.Err() == nil; first = false {
		probe, cancel := context.WithTimeout(ctx, 4*time.Second)
		err := check(probe)
		cancel()
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			err = coffer.ErrOffline
		}
		same := previous == nil && err == nil || previous != nil && err != nil && previous.Error() == err.Error()
		if first || !same {
			notify(err)
			previous = err
		}
		if errors.Is(err, coffer.ErrUnpaired) {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(12 * time.Second):
		}
	}
}
