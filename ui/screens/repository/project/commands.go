package project

import (
	"context"
	"path/filepath"
	"strings"

	"orchard/internal/core"
	"orchard/internal/project"
	"orchard/internal/tasks"
)

// detected is a repository's project, once looked for.
type detected struct {
	project project.Project
	ok      bool
}

// Detect looks for the project of a repository, once per opening.
func (b *ProjectBar) Detect(r *core.RepoState) {
	id, path := r.ID, r.Path
	core.Query(b.env.WS, func(context.Context) (detected, error) {
		p, ok, err := project.Detect(path)
		return detected{p, ok}, err
	}, func(d detected, err error) {
		b.env.Fail("Reading the project", err)
		b.found[id] = d
	})
}

func (b *ProjectBar) current() (project.Project, bool) {
	d, ok := b.found[b.repoID()]
	return d.project, ok && d.ok
}

func (b *ProjectBar) start(kind, title string, steps []project.Command) {
	r := b.env.WS.Repo(b.repoID())
	if r == nil || len(steps) == 0 {
		return
	}
	b.env.Tasks.Start(r.ID, r.Path, kind, title, steps)
}

// toggle starts a run or dev task, or stops it when it's running.
func (b *ProjectBar) toggle(kind string) {
	if t := b.env.Tasks.Running(b.repoID(), kind); t != nil {
		t.Stop()
		return
	}
	p, ok := b.current()
	if !ok {
		return
	}
	switch {
	case p.Kind == project.Giode:
		b.start(kind, "Run", project.GiodeRun())
	case p.Kind == project.Go:
		b.start(kind, "Run", project.GoRun())
	case kind == taskDev:
		b.start(kind, "Dev", p.NodeScript("dev"))
	default:
		b.start(kind, "Run", p.NodeScript("start"))
	}
}

func (b *ProjectBar) startBuild() {
	p, ok := b.current()
	if !ok {
		return
	}
	switch p.Kind {
	case project.Giode:
		targets := b.targets.Targets()
		b.start(taskBuild, "Build "+strings.Join(targets, ", "), project.GiodeBuild(targets))
	case project.Go:
		b.start(taskBuild, "Build", project.GoBuild())
	default:
		b.start(taskBuild, "Build", p.NodeScript("build"))
	}
}

func (b *ProjectBar) openOutput() {
	if r := b.env.WS.Repo(b.repoID()); r != nil {
		b.env.Reveal(filepath.Join(r.Path, "dist"))
	}
}

// running reports whether a task of kind runs for the repository.
func (b *ProjectBar) running(kind string) bool {
	t := b.env.Tasks.Running(b.repoID(), kind)
	return t != nil && t.State() == tasks.Running
}
