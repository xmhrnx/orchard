package branch

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
)

// act runs a git action in repository id and reloads the list.
func (v *View) act(id, busy, success string, fn func(ctx context.Context, path string) error) {
	v.env.WS.Do(id, busy, fn, func(err error) {
		v.env.Done(success, err)
		v.load()
	})
}

func (v *View) newBranch() {
	id := v.repo.ID
	v.prompt.Ask("New branch", "Branch name (created from the current commit)", "feature/…", "", "Create & switch", func(name string) {
		v.act(id, "Branching", "Switched to "+name, func(ctx context.Context, path string) error {
			return gitx.CreateBranch(ctx, path, name, "", true)
		})
	})
}

func (v *View) pruneMerged() {
	v.env.WS.Do(v.repo.ID, "Pruning", func(ctx context.Context, path string) error {
		gone, err := gitx.PruneMergedBranches(ctx, path)
		v.env.App.Post(func() {
			if err == nil {
				v.env.Toasts.Show(giode.ToastSuccess, fmt.Sprintf("Removed %d merged branches", len(gone)))
			}
		})
		return err
	}, func(err error) {
		v.env.Fail("Pruning", err)
		v.load()
	})
}

func (v *View) confirmDelete(force bool) {
	var targets []gitx.Branch
	remote := 0
	for _, b := range v.branches {
		if v.sel.Has(branchKey(b)) {
			targets = append(targets, b)
			if b.Remote {
				remote++
			}
		}
	}
	body := fmt.Sprintf("%d branches will be deleted.", len(targets))
	if remote > 0 {
		body += fmt.Sprintf(" %d of them are remote: they will be deleted on the server for everyone.", remote)
	}
	if force {
		body += " Unmerged work on local branches will be lost."
	}
	id := v.repo.ID
	v.confirm.Ask("Delete branches?", body, "Delete", true, func() {
		v.sel.Clear()
		v.act(id, "Deleting branches", fmt.Sprintf("Deleted %d branches", len(targets)), func(ctx context.Context, path string) error {
			return gitx.DeleteBranches(ctx, path, targets, force)
		})
	})
}

func (v *View) rename(b gitx.Branch) {
	if b.Remote {
		v.env.Toasts.Show(giode.ToastInfo, "Remote branches are renamed on the server")
		return
	}
	id := v.repo.ID
	v.prompt.Ask("Rename "+b.Name, "New name", "", b.Name, "Rename", func(name string) {
		v.act(id, "Renaming", "Renamed to "+name, func(ctx context.Context, path string) error { return gitx.RenameBranch(ctx, path, b.Name, name) })
	})
}
