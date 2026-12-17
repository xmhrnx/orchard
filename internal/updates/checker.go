package updates

import (
	"context"
	"time"
)

// Checker is owned by the UI goroutine. Only the HTTP request and timer
// run in the background. A manual check can join an automatic one.
type Checker struct {
	post               func(func())
	done               func(Release, error, bool)
	fetch              func(context.Context) (Release, error)
	timer              *time.Timer
	active             *request
	automatic, stopped bool
	pendingRetries     int
}

type request struct {
	cancel context.CancelFunc
	manual bool
}

// New posts results to the UI. The last argument to done indicates a manual check.
func New(post func(func()), done func(Release, error, bool)) *Checker {
	return &Checker{post: post, done: done, fetch: latest}
}

func (c *Checker) Checking() bool { return c.active != nil }

func (c *Checker) Check() { c.start(true) }

// SetAutomatic runs immediately on enable, then once per day while open.
func (c *Checker) SetAutomatic(on bool) {
	if c.automatic == on || c.stopped {
		return
	}
	c.automatic = on
	if on {
		c.start(false)
	} else {
		c.cancelTimer()
		if c.active != nil && !c.active.manual {
			c.cancelRequest()
		}
	}
}

func (c *Checker) start(manual bool) {
	if c.stopped || (!manual && !c.automatic) {
		return
	}
	if c.active != nil {
		c.active.manual = c.active.manual || manual
		return
	}
	c.cancelTimer()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	req := &request{cancel: cancel, manual: manual}
	c.active = req
	go func() {
		defer cancel()
		release, err := c.fetch(ctx)
		c.post(func() {
			if c.active != req {
				return
			}
			c.active = nil
			if c.automatic {
				// A published tag can precede the release workflow's uploads.
				delay := 24 * time.Hour
				if err == nil && release.Pending && c.pendingRetries < 3 {
					delay = 30 * time.Minute
					c.pendingRetries++
				} else {
					c.pendingRetries = 0
				}
				c.timer = time.AfterFunc(delay, func() {
					c.post(func() { c.start(false) })
				})
			}
			c.done(release, err, req.manual)
		})
	}()
}

func (c *Checker) cancelTimer() {
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
}

func (c *Checker) cancelRequest() {
	if c.active != nil {
		c.active.cancel()
		c.active = nil
	}
}

// Stop cancels work and ignores any results queued before shutdown.
func (c *Checker) Stop() {
	c.stopped = true
	c.cancelTimer()
	c.cancelRequest()
}
