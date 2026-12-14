package clone

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// cloneJob is one clone in flight or finished.
type cloneJob struct {
	name     string
	dest     string
	progress gitx.Progress
	done     bool
	err      error
}

// CloneJobs runs clones and shows their live progress.
type CloneJobs struct {
	env  *env.Env
	jobs []*cloneJob
}

// NewCloneJobs creates the list. Create it once.
func NewCloneJobs(e *env.Env) *CloneJobs { return &CloneJobs{env: e} }

// Start clones a repository, showing its progress in the list.
func (c *CloneJobs) Start(req core.CloneRequest) {
	job := &cloneJob{name: gitx.RepoNameFromURL(req.URL), dest: req.Dest(), progress: gitx.Progress{Phase: "Starting"}}
	c.jobs = append([]*cloneJob{job}, c.jobs...)
	c.env.WS.Clone(req, func(p gitx.Progress) { job.progress = p }, func(err error) {
		job.done, job.err = true, err
		if err != nil {
			c.env.Fail("Cloning "+job.name, err)
		} else {
			c.env.Toasts.Show(giode.ToastSuccess, job.name+" is ready")
		}
	})
}

// Active reports how many clones are still running.
func (c *CloneJobs) Active() int {
	n := 0
	for _, j := range c.jobs {
		if !j.done {
			n++
		}
	}
	return n
}

// Layout draws the list; it is empty until a clone starts.
func (c *CloneJobs) Layout(gtx giode.Context) giode.Dimensions {
	if len(c.jobs) == 0 {
		return noCloneJobs().Layout(gtx)
	}
	rows := []giode.Element{cloneJobsText()}
	for _, j := range c.jobs {
		rows = append(rows, c.row(j))
	}
	return cloneJobList(rows).Layout(gtx)
}

func (c *CloneJobs) row(j *cloneJob) giode.Element {
	status := giode.Element(cloneJobRowText(j))
	icon, tint := "clone", theme.Primary
	switch {
	case j.err != nil:
		icon, tint = "alert", theme.Danger
		status = cloneError(j)
	case j.done:
		icon = "check"
		status = cloneSuccess(j)
	}

	return cloneJobRowView(icon, tint, j, status)
}
