// Package env is what every screen needs from the app: the window, the
// workspace, notifications and navigation.
package env

import (
	"context"
	"errors"
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/system/open"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/internal/tasks"
)

// Env is shared by all screens. It is used on the UI goroutine only.
type Env struct {
	App    *giode.App
	WS     *core.Workspace
	Tasks  *tasks.Runner
	Toasts *giode.ToasterElement
	Nav    *Navigator
	// ConnectHost opens Accounts with the connect dialog filled in for a
	// host, so a login git was refused can be added in one step.
	ConnectHost     func(host string)
	OpenCoffer      func()
	CofferConnected func() bool
}

// CanSignWithCoffer is shared by the project toolbar and target picker.
func (e *Env) CanSignWithCoffer() bool {
	return e.CofferConnected != nil && e.CofferConnected()
}

// Fail shows an error toast; a nil error does nothing.
func (e *Env) Fail(what string, err error) {
	if err == nil {
		return
	}
	msg := fmt.Sprintf("%s: %v", what, err)
	if gitx.IsAuthError(err) {
		e.offerAccount(giode.ToastError, msg, e.currentHost())
		return
	}
	e.Toasts.Show(giode.ToastError, msg)
}

// currentHost is the host of the repository on screen, if any.
func (e *Env) currentHost() string {
	if r := e.WS.Repo(e.Nav.Current().RepoID); r != nil {
		return core.HostOf(r)
	}
	return ""
}

// offerAccount shows a refused-login message with a way to connect an account.
func (e *Env) offerAccount(kind giode.ToastKind, msg, host string) {
	if host == "" || e.ConnectHost == nil {
		e.Toasts.Show(kind, msg)
		return
	}
	e.Toasts.ShowAction(kind, msg+" Connect an account for "+host+" so git can sign in.", "Connect account", func() { e.ConnectHost(host) })
}

// Done shows a success toast, or an error toast when err is set.
func (e *Env) Done(success string, err error) {
	if err != nil {
		if gitx.IsAuthError(err) {
			e.offerAccount(giode.ToastError, err.Error(), e.currentHost())
			return
		}
		e.Toasts.Show(giode.ToastError, err.Error())
		return
	}
	e.Toasts.Show(giode.ToastSuccess, success)
}

// Report shows the summary of a bulk operation.
func (e *Env) Report(r core.Result) {
	kind := giode.ToastSuccess
	if len(r.Failed) > 0 {
		kind = giode.ToastWarning
		if r.Done == 0 {
			kind = giode.ToastError
		}
	}
	if hosts := r.AuthHosts(); len(hosts) > 0 {
		e.offerAccount(kind, r.Summary(), hosts[0])
		return
	}
	e.Toasts.Show(kind, r.Summary())
}

// ReportFailures shows a bulk operation's summary only when something
// failed, for background work the user didn't start.
func (e *Env) ReportFailures(r core.Result) {
	if len(r.Failed) > 0 {
		e.Report(r)
	}
}

// PickFolder asks for a folder and calls done with it on the UI
// goroutine; cancelling calls nothing.
func (e *Env) PickFolder(title, start string, done func(string)) {
	go func() {
		dir, err := files.PickFolder(context.Background(), e.App, files.FolderOptions{Title: title, Directory: start})
		e.App.Post(func() {
			switch {
			case errors.Is(err, giode.ErrCanceled):
			case err != nil:
				e.Fail("Choosing a folder", err)
			default:
				done(dir)
			}
		})
	}()
}

// OpenURL opens a web page in the browser.
func (e *Env) OpenURL(url string) {
	go func() {
		err := open.URL(context.Background(), e.App, url)
		e.App.Post(func() { e.Fail("Opening "+url, err) })
	}()
}

// Reveal opens a folder in the system's file manager.
func (e *Env) Reveal(path string) {
	go func() {
		err := open.Folder(context.Background(), e.App, path)
		e.App.Post(func() { e.Fail("Opening folder", err) })
	}()
}

// Terminal opens a terminal window in a folder.
func (e *Env) Terminal(path string) {
	go func() {
		err := openTerminal(path)
		e.App.Post(func() { e.Fail("Opening terminal", err) })
	}()
}

// Copy puts text on the clipboard and confirms it.
func (e *Env) Copy(label, text string) {
	e.App.SetClipboard(text)
	e.Toasts.Show(giode.ToastInfo, label+" copied")
}
