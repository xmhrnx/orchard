package workflow

import (
	"context"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/internal/forge"
)

func (d *RunWorkflowDialog) close() {
	d.open = false
	d.request.Next()
}

// Open shows the dialog for a hosted repository, on branch ref.
func (d *RunWorkflowDialog) Open(acc forge.Account, slug, ref string) {
	d.account, d.slug, d.open, d.loading = acc, slug, true, true
	request := d.request.Next()
	d.submitting = false
	d.start.Loading(false)
	d.workflows = nil
	d.pick.SetOptions("Loading…")
	d.ref.SetText(ref)
	core.Query(d.env.WS, func(ctx context.Context) ([]forge.Workflow, error) {
		client, err := d.env.WS.Client(acc)
		if err != nil {
			return nil, err
		}
		wf, ok := forge.WorkflowsOf(client)
		if !ok {
			return nil, forge.ErrNoWorkflows
		}
		return wf.WorkflowDefinitions(ctx, slug)
	}, func(list []forge.Workflow, err error) {
		if !d.open || !d.request.Current(request) {
			return
		}
		d.loading = false
		if err != nil {
			d.env.Fail("Loading workflows", err)
			return
		}
		d.workflows = list
		names := make([]string, len(list))
		for i, w := range list {
			names[i] = w.Name + "  ·  " + w.Path
		}
		if len(names) == 0 {
			names = []string{"No workflows found"}
		}
		d.pick.SetOptions(names...)
	})
}

func (d *RunWorkflowDialog) submit() {
	i, ref := d.pick.Selected(), strings.TrimSpace(d.ref.Text())
	if !d.open || d.submitting || d.loading || i < 0 || i >= len(d.workflows) || ref == "" {
		return
	}
	w, acc, slug := d.workflows[i], d.account, d.slug
	request := d.request.Next()
	d.submitting = true
	d.start.Loading(true)
	core.Query(d.env.WS, func(ctx context.Context) (struct{}, error) {
		client, err := d.env.WS.Client(acc)
		if err != nil {
			return struct{}{}, err
		}
		wf, ok := forge.WorkflowsOf(client)
		if !ok {
			return struct{}{}, forge.ErrNoWorkflows
		}
		return struct{}{}, wf.DispatchWorkflow(ctx, slug, w.ID, ref)
	}, func(_ struct{}, err error) {
		current := d.request.Current(request)
		if current {
			d.submitting = false
			d.start.Loading(false)
		}
		if err != nil {
			d.env.Fail("Starting "+w.Name, err)
			return
		}
		if current {
			d.close()
		}
		d.env.Toasts.Show(giode.ToastSuccess, w.Name+" started on "+ref)
		if current {
			d.onStarted()
		}
	})
}
