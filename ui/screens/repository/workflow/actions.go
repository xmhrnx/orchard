package workflow

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
)

// applicable keeps the runs an action makes sense for: re-run and delete
// finished runs, cancel running ones.
func (v *View) applicable(act runAction, ids []string) []forge.WorkflowRun {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []forge.WorkflowRun
	for _, r := range v.data.runs {
		if want[r.ID] && r.State.Active() == (act == actCancel) {
			out = append(out, r)
		}
	}
	return out
}

func (v *View) supports(act runAction) bool {
	c := v.data.caps
	return [...]bool{c.Rerun, c.Cancel, c.Delete}[act]
}

func (v *View) confirmBulk(act runAction, ids []string) {
	if !v.supports(act) {
		v.env.Toasts.Show(giode.ToastInfo, v.account.Kind.Title()+" doesn't offer this through its API")
		return
	}
	runs := v.applicable(act, ids)
	skipped := len(ids) - len(runs)
	verb := [...]string{"Re-run", "Cancel", "Delete"}[act]
	if len(runs) == 0 {
		why := [...]string{"Only finished runs can be re-run.", "Only queued or running runs can be cancelled.", "Only finished runs can be deleted."}[act]
		v.env.Toasts.Show(giode.ToastInfo, why)
		return
	}
	n := components.Plural(len(runs), "run", "runs")
	body := fmt.Sprintf("%s will be %s.", n, [...]string{"started again", "stopped", "deleted with their logs"}[act])
	if skipped > 0 {
		body += " " + components.Plural(skipped, "selected run doesn't apply and is", "selected runs don't apply and are") + " left alone."
	}
	acc, slug := v.account, v.slug
	v.confirm.Ask(verb+" "+n+"?", body, verb, act == actDelete, func() {
		v.sel.Clear()
		v.apply(acc, slug, act, runs)
	})
}

// apply re-runs, cancels or deletes runs of the repository slug.
func (v *View) apply(acc forge.Account, slug string, act runAction, runs []forge.WorkflowRun) {
	env.ForgeBulk(v.env, acc, runs, func(r forge.WorkflowRun) string { return fmt.Sprintf("run #%d", r.Number) },
		func(ctx context.Context, c forge.Client, r forge.WorkflowRun) error {
			wf, ok := forge.WorkflowsOf(c)
			if !ok {
				return forge.ErrNoWorkflows
			}
			switch act {
			case actRerun:
				return wf.RerunWorkflow(ctx, slug, r.ID)
			case actCancel:
				return wf.CancelWorkflow(ctx, slug, r.ID)
			}
			return wf.DeleteWorkflowRun(ctx, slug, r.ID)
		}, func(ok int, err error) {
			if ok > 0 {
				v.env.Toasts.Show(giode.ToastSuccess, [...]string{"Restarted", "Cancelled", "Deleted"}[act]+" "+components.Plural(ok, "run", "runs"))
			}
			v.env.Fail("Some runs failed", err)
			v.load()
		})
}
