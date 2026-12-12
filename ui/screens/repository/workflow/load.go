package workflow

import (
	"context"
	"errors"
	"time"

	"orchard/internal/core"
	"orchard/internal/forge"
)

// workflowPoll is how often runs refresh while some are still going.
const workflowPoll = 8 * time.Second

// workflowsData is a loaded run list and what the service allows.
type workflowsData struct {
	runs []forge.WorkflowRun
	caps forge.WorkflowCaps
}

// Open loads the runs of a repository.
func (v *View) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.sel.Clear()
		v.data = workflowsData{}
		v.confirm.Close()
	}
	v.repo = r
	v.account, v.slug, v.linked = v.env.WS.HostedRepo(r)
	v.supported = true
	v.load()
}

func (v *View) load() {
	if !v.linked {
		return
	}
	v.fresh.Mark(v.repo)
	acc, slug, repoID := v.account, v.slug, v.repo.ID
	v.loading = true
	core.Query(v.env.WS, func(ctx context.Context) (workflowsData, error) {
		client, err := v.env.WS.Client(acc)
		if err != nil {
			return workflowsData{}, err
		}
		wf, ok := forge.WorkflowsOf(client)
		if !ok {
			return workflowsData{}, forge.ErrNoWorkflows
		}
		runs, err := wf.WorkflowRuns(ctx, slug)
		return workflowsData{runs: runs, caps: wf.WorkflowCaps()}, err
	}, func(d workflowsData, err error) {
		if v.repo == nil || v.repo.ID != repoID {
			return
		}
		v.loading, v.loadErr = false, nil
		if errors.Is(err, forge.ErrNoWorkflows) {
			v.supported = false
			return
		}
		if err != nil {
			v.loadErr = err
			return
		}
		v.data = d
		v.sel.Retain(v.allIDs())
		v.schedulePoll()
	})
}

// schedulePoll refreshes the runs shortly while any is still going and
// the tab is on screen, so statuses update without reloading by hand.
func (v *View) schedulePoll() {
	active := false
	for _, r := range v.data.runs {
		active = active || r.State.Active()
	}
	if !active || v.polling {
		return
	}
	v.polling = true
	repoID := v.repo.ID
	time.AfterFunc(workflowPoll, func() {
		v.env.App.Post(func() {
			v.polling = false
			if v.repo != nil && v.repo.ID == repoID && time.Since(v.laidOut) < 2*time.Second {
				v.load()
			}
		})
	})
}
