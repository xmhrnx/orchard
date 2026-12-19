// Package recreate shares the confirmation and execution flow between
// the Tags menu and the Releases detail panel.
package recreate

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
)

// Action tracks the pending confirmation for one view.
type Action struct {
	generation env.Generation
	checking   bool
}

// Reset detaches checks and callbacks for the previous repository.
func (a *Action) Reset() {
	a.generation.Next()
	a.checking = false
}

// Ask snapshots the tag and its matching release before showing exactly
// what will be replaced. ExpectedID is empty when invoked from Tags.
func (a *Action) Ask(e *env.Env, confirm *components.ConfirmDialog, r *core.RepoState, name, expectedID string, done func(core.Recreation, forge.Release)) {
	if a.checking || r.Busy != "" {
		e.Toasts.Show(giode.ToastInfo, "Wait for the current operation to finish")
		return
	}
	a.checking = true
	generation := a.generation.Next()
	acc, slug, _ := e.WS.HostedRepo(r)
	id, path, origin := r.ID, r.Path, r.Origin
	e.Toasts.Show(giode.ToastInfo, "Checking tag and release for "+name)
	core.Query(e.WS, func(ctx context.Context) (core.Recreation, error) {
		return e.WS.PrepareRecreation(ctx, path, origin, name, acc, slug)
	}, func(plan core.Recreation, err error) {
		if !a.generation.Current(generation) {
			return
		}
		a.checking = false
		if err != nil {
			e.Fail("Checking "+name, err)
			return
		}
		if expectedID != "" && plan.Release.ID != expectedID {
			e.Toasts.Show(giode.ToastWarning, "The release or its origin tag changed. Reload and try again.")
			return
		}
		title, body := confirmation(plan)
		confirm.Ask(title, body, "Recreate", true, func() {
			current, repo, _ := e.WS.HostedRepo(r)
			if e.WS.Repo(id) != r || r.Busy != "" || r.Origin != origin || current != acc || repo != slug {
				e.Toasts.Show(giode.ToastWarning, "Repository or account changed. Try again.")
				return
			}
			var result forge.Release
			e.WS.Do(id, "Recreating "+name, func(ctx context.Context, dir string) error {
				var err error
				result, err = e.WS.Recreate(ctx, dir, plan)
				return err
			}, func(err error) {
				e.Done("Recreated "+name, err)
				if a.generation.Current(generation) {
					done(plan, result)
				}
			})
		})
	})
}

func confirmation(p core.Recreation) (string, string) {
	tag := p.Tag
	short := p.Target[:min(10, len(p.Target))]
	where := "on this computer only"
	if tag.Remote {
		where = "on origin"
	}
	body := fmt.Sprintf("Delete and recreate %s %s at the latest checked-out commit (HEAD %s).", tag.Name, where, short)
	if p.Release.ID == "" {
		if tag.Remote {
			if p.Account.ID == "" || p.Account.Kind == forge.Bitbucket {
				body += " Orchard cannot check releases for this host. Only the tag will be recreated."
			} else {
				body += " No matching release was found."
			}
		}
		return "Recreate tag?", body
	}
	body += fmt.Sprintf(" The release %q will also be deleted and recreated with its original name, notes and release settings.", p.Release.Name)
	if n := len(p.Release.Assets); n > 0 {
		body += " " + components.Plural(n, "attached file or link", "attached files or links") + " and download counts will be lost."
	}
	return "Recreate tag and release?", body
}
