package settings

import (
	"context"
	"fmt"
	"log"
	"orchard/internal/selfupdate"
	"time"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/updates"
)

type installation struct {
	transfer   *transfer
	ready      *updates.Package
	installing bool
	restart    updates.Relaunch
}

type transfer struct {
	cancel context.CancelFunc
	result chan downloadResult
}

type downloadResult struct {
	pkg *updates.Package
	err error
}

func (i *installation) inProgress() bool {
	return i.transfer != nil || i.ready != nil || i.installing || i.restart != nil
}

func (u *Updates) handleUpdate() {
	switch {
	case u.installing || (u.checker.Checking() && !u.inProgress()):
	case u.transfer != nil:
		u.transfer.cancel()
	case u.ready != nil:
		if !u.busy() {
			u.install()
		}
	case u.restart != nil:
		if !u.busy() {
			u.env.App.Quit()
		}
	case u.release.Available() && u.release.NewerThan(u.current):
		u.download()
	}
}

func (u *Updates) busy() bool {
	if u.env.WS.Busy() == 0 && !u.env.Tasks.AnyRunning() {
		return false
	}
	u.env.Toasts.Show(giode.ToastInfo, "Finish running tasks and Git operations before restarting Orchard.")
	return true
}

func (u *Updates) download() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	t := &transfer{cancel: cancel, result: make(chan downloadResult, 1)}
	u.transfer = t
	r := u.release
	u.status = "Downloading Orchard " + r.Tag + "…"
	go func() {
		defer cancel()
		pkg, err := r.Download(ctx, u.current, func(percent int) {
			u.env.App.Post(func() {
				if u.transfer == t {
					u.status = fmt.Sprintf("Downloading Orchard %s · %d%%", r.Tag, percent)
				}
			})
		})
		if ctx.Err() == context.Canceled {
			err = context.Canceled
		}
		t.result <- downloadResult{pkg, err}
		u.env.App.Post(func() {
			if u.transfer != t {
				return
			}
			u.transfer = nil
			result := <-t.result
			if result.err != nil {
				if result.pkg != nil {
					result.pkg.Discard()
				}
				if result.err == context.Canceled {
					u.status = "Download cancelled."
					return
				}
				u.failure(result.err)
				return
			}
			u.ready = result.pkg
			u.status = "Verified " + r.Tag + ". Save your work before installing. Orchard will close."
		})
	}()
}

func (u *Updates) install() {
	pkg := u.ready
	u.ready = nil
	u.installing = true
	u.status = "Installing Orchard " + u.release.Tag + "…"
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		restart, err := pkg.Install(ctx)
		pkg.Discard()
		u.env.App.Post(func() {
			u.installing = false
			if err != nil {
				u.failure(err)
				return
			}
			u.restart = restart
			if restart != nil && u.busy() {
				u.status = "Update installed. Restart Orchard when your tasks finish."
				return
			}
			u.env.App.Quit()
		})
	}()
}

func (u *Updates) failure(err error) {
	u.status = err.Error()
	u.env.Toasts.Show(giode.ToastError, u.status)
}

// CanClose prevents an interrupted bundle swap or package installation.
func (u *Updates) CanClose() bool {
	if u.installing {
		u.env.Toasts.Show(giode.ToastInfo, "Wait for the update to finish before closing Orchard.")
	}
	return !u.installing
}

// Giode releases its single-instance lock before calling OnShutdown.
func (u *Updates) Stop() {
	selfupdate.SetEnabled(false)
	u.checker.Stop()
	if t := u.transfer; t != nil {
		u.transfer = nil
		t.cancel()
		if result := <-t.result; result.pkg != nil {
			result.pkg.Discard()
		}
	}
	if u.ready != nil {
		u.ready.Discard()
	}
	if u.restart != nil {
		if err := u.restart(); err != nil {
			log.Printf("Restarting Orchard: %v", err)
		}
	}
}
