package project

import (
	"strings"

	"orchard/internal/project"
	"orchard/internal/tasks"
)

func (b *ProjectBar) tool(title string, args ...string) {
	b.start(taskTool, title, project.GiodeTool(args...))
}

// setup runs giode doctor install for setups (android, linux, windows,
// macos, ios or all) in the console, and checks again with doctor when
// it ends.
func (b *ProjectBar) setup(setups ...string) {
	r := b.env.WS.Repo(b.repoID())
	if r == nil || len(setups) == 0 {
		return
	}
	b.setups[r.ID] = b.env.Tasks.Start(r.ID, r.Path, taskSetup, "Set up "+strings.Join(setups, ", "), project.GiodeSetup(setups...))
}

// settingUp names the setups running for the repository, or "".
func (b *ProjectBar) settingUp() string {
	t := b.setups[b.repoID()]
	if t == nil || t.State() != tasks.Running {
		return ""
	}
	return strings.TrimPrefix(t.Title, "Set up ")
}

// afterSetup runs doctor again once a setup task has ended, for every
// project: the tools are installed for the whole computer.
func (b *ProjectBar) afterSetup() {
	for id, t := range b.setups {
		if t.State() != tasks.Running {
			delete(b.setups, id)
			b.doctor.refreshAll()
		}
	}
}

func (b *ProjectBar) install() {
	if p, ok := b.current(); ok {
		b.start(taskTool, "Install", p.NodeInstall())
	}
}
