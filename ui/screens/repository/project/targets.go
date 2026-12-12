package project

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/project"
)

func (p *BuildTargetsPanel) dir() string {
	if r := p.env.WS.Repo(p.repoID()); r != nil {
		return r.Path
	}
	return ""
}

// Targets is what Build builds for the repository: the saved choice, or
// this computer's own platform before anything was chosen.
func (p *BuildTargetsPanel) Targets() []string {
	if r := p.env.WS.Repo(p.repoID()); r != nil && len(r.BuildTargets) > 0 {
		return r.BuildTargets
	}
	return project.DefaultTargets()
}

func (p *BuildTargetsPanel) set(id string, on bool) {
	var next []string
	for _, t := range project.Targets {
		chosen := t.ID == id && on
		if t.ID != id {
			for _, cur := range p.Targets() {
				chosen = chosen || cur == t.ID
			}
		}
		if chosen {
			next = append(next, t.ID)
		}
	}
	if len(next) == 0 {
		p.env.Toasts.Show(giode.ToastInfo, "Keep at least one target")
		return
	}
	p.env.Fail("Saving build targets", p.env.WS.SetBuildTargets(p.repoID(), next))
}

// missingSetups lists the distinct setups the unbuildable targets need.
func missingSetups(d project.Doctor) []string {
	var out []string
	for _, t := range project.Targets {
		if !t.Settable() || d.Available(t).OK {
			continue
		}
		seen := false
		for _, s := range out {
			seen = seen || s == t.Setup
		}
		if !seen {
			out = append(out, t.Setup)
		}
	}
	return out
}
