package shell

import (
	"context"
	"errors"
	"time"

	"orchard/internal/coffer"
)

// Start begins polling Coffer.
func (c *CofferConnection) Start() { c.check() }

// Stop ends the polling.
func (c *CofferConnection) Stop() {
	c.stopped = true
	if c.stopPoll != nil {
		c.stopPoll()
	}
}

// Connected reports a verified local connection. A
// routine refresh retains the last verified state until the probe returns.
func (c *CofferConnection) Connected() bool {
	return c.checked && c.err == nil
}

func (c *CofferConnection) status() (string, string) {
	switch {
	case !c.checked:
		return "checking…", "Checking the local Coffer connection."
	case c.err == nil:
		return "connected", "Coffer is unlocked and available for matched projects."
	case errors.Is(c.err, coffer.ErrOffline):
		return "unavailable", c.err.Error()
	default:
		return "not verified", c.err.Error()
	}
}

func (c *CofferConnection) check() {
	if c.stopped || c.checking {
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
			if ctx.Err() != nil {
				return
			}
			c.checking, c.checked, c.err = false, true, err
		})
	})
}

// pollCoffer verifies the connection in the background. Only the initial result
// and transitions need a UI frame. Opening the dialog restarts it.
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
		select {
		case <-ctx.Done():
			return
		case <-time.After(12 * time.Second):
		}
	}
}
