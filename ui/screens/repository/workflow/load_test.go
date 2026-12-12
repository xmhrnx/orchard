package workflow

import (
	"testing"
	"time"

	"orchard/internal/forge"
	"orchard/ui/env"
)

func TestPollDeadlineFollowsActiveRuns(t *testing.T) {
	now := time.Now()
	v := &View{}
	v.data.runs = []forge.WorkflowRun{{State: forge.RunSucceeded}}
	v.schedulePoll(now)
	if v.pollDue(now.Add(time.Hour)) {
		t.Fatal("completed runs scheduled a refresh")
	}
	v.data.runs = append(v.data.runs, forge.WorkflowRun{State: forge.RunRunning})
	v.schedulePoll(now)
	if v.pollDue(now) || !v.pollDue(now.Add(workflowPoll)) {
		t.Fatal("running workflow needs a delayed refresh")
	}
	old := v.loads.Next()
	v.load() // switching to an unlinked repository invalidates a pending request
	if v.pollDue(now.Add(time.Hour)) || v.loads.Current(old) {
		t.Fatal("old repository retained a scheduled or pending refresh")
	}
}

func TestClosedWorkflowDialogRejectsLateResults(t *testing.T) {
	d := NewRunWorkflowDialog(&env.Env{}, func() {})
	d.open = true
	old := d.request.Next()
	d.close()
	if d.open || d.request.Current(old) {
		t.Fatal("closed dialog still accepts its previous workflow definitions")
	}
}
