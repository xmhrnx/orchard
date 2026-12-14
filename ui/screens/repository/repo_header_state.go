package repository

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/screens/repository/project"
	"orchard/ui/theme"
)

// RepoHeader is the top of a repository page: identity, branch, status
// and the everyday sync actions.
type RepoHeader struct {
	env      *env.Env
	repoID   func() string
	back     *components.IconAction
	path     *giode.PressableElement
	fetch    *giode.ButtonElement
	pull     *giode.ButtonElement
	push     *giode.ButtonElement
	project  *project.ProjectBar
	reveal   *components.IconAction
	terminal *components.IconAction
	more     *giode.MenuElement
	moreBtn  giode.Element
}

func (h *RepoHeader) handleBack() { h.env.Nav.Open(env.PageRepos) }

func (h *RepoHeader) handleReveal() { h.env.Reveal(h.repo().Path) }

func (h *RepoHeader) handleTerminal() { h.env.Terminal(h.repo().Path) }

func (h *RepoHeader) handleCopyPath() { h.env.Copy("Path", h.repo().Path) }

func (h *RepoHeader) handlePath(giode.ClickEvent) { h.env.Copy("Path", h.repo().Path) }

// NewRepoHeader creates the header for whichever repository repoID
// names; showConsole reopens the task console. Create it once.
func NewRepoHeader(e *env.Env, repoID func() string, project *project.ProjectBar, showConsole func()) *RepoHeader {
	h := &RepoHeader{env: e, repoID: repoID, project: project}
	run := func(op core.Operation) func() {
		return func() { e.WS.Run(op, []string{repoID()}, e.Report) }
	}
	h.bindControls(run, showConsole)
	h.moreBtn = h.more.Trigger(repoHeaderMore(func() {}))
	h.path = h.newPath(func(s giode.PressState) giode.Element {
		st := theme.Ellipsis(theme.CodeDim)
		if s.Hovered {
			st.Color = theme.Primary
		}
		return h.newRepoHeaderRow(st)
	})
	return h
}

func (h *RepoHeader) repo() *core.RepoState {
	if r := h.env.WS.Repo(h.repoID()); r != nil {
		return r
	}
	return &core.RepoState{}
}

// Layout draws the header.
func (h *RepoHeader) Layout(gtx giode.Context) giode.Dimensions {
	r := h.repo()
	busy := r.Busy != ""
	for _, b := range []*giode.ButtonElement{h.fetch, h.pull, h.push} {
		b.Disabled(busy)
	}
	h.pull.Loading(r.Busy == core.OpPull.Label())
	h.fetch.Loading(r.Busy == core.OpFetch.Label())
	h.push.Loading(r.Busy == core.OpPush.Label())
	return h.view(r).Layout(gtx)
}
