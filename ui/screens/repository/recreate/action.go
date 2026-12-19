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
		label, busy, success := "Recreate", "Recreating tag and release for ", "Recreated tag and release for "
		if plan.FinishRelease() {
			label, busy, success = "Finish release", "Restoring release for ", "Restored release for "
		}
		confirm.Ask(title, body, label, !plan.FinishRelease(), func() {
			current, repo, _ := e.WS.HostedRepo(r)
			if e.WS.Repo(id) != r || r.Busy != "" || r.Origin != origin || current != acc || repo != slug {
				e.Toasts.Show(giode.ToastWarning, "Repository or account changed. Try again.")
				return
			}
			var result forge.Release
			e.WS.Do(id, busy+name, func(ctx context.Context, dir string) error {
				var err error
				result, err = e.WS.Recreate(ctx, dir, plan)
				return err
			}, func(err error) {
				e.Done(success+name, err)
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
	if p.FinishRelease() {
		return "Finish release?", fmt.Sprintf("Tag %s already moved to %s. Restore release %q with its saved notes and settings.", tag.Name, short, p.Release.Name)
	}
	old := tag.Commit[:min(10, len(tag.Commit))]
	body := fmt.Sprintf("Publish tag %s to origin at %s (%s), moving it from %s.", tag.Name, short, p.Source, old)
	if tag.Remote {
		body = fmt.Sprintf("Move tag %s on origin from %s to %s (%s).", tag.Name, old, short, p.Source)
	}
	switch {
	case p.Release.ID != "":
		body += fmt.Sprintf(" Replace release %q with the same name, notes and settings.", p.Release.Name)
	case p.Recovered():
		body += fmt.Sprintf(" Restore release %q with its saved notes and settings.", p.Release.Name)
	default:
		body += fmt.Sprintf(" Publish a new release named %q", tag.Name)
		if tag.Object != tag.Commit {
			body += " using the tag annotation as its notes"
		}
		body += "."
	}
	if p.Release.Draft {
		body += " The release will stay a draft."
	}
	if n := len(p.Release.Assets); n > 0 {
		body += " " + components.Plural(n, "attached file or link", "attached files or links") + " and download counts will be lost."
	}
	return "Recreate tag and release?", body
}
