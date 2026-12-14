package repository

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/screens/repository/branch"
	"orchard/ui/screens/repository/changes"
	"orchard/ui/screens/repository/history"
	"orchard/ui/screens/repository/insights"
	"orchard/ui/screens/repository/project"
	"orchard/ui/screens/repository/pull"
	"orchard/ui/screens/repository/release"
	"orchard/ui/screens/repository/remote"
	"orchard/ui/screens/repository/rewrite"
	"orchard/ui/screens/repository/stash"
	"orchard/ui/screens/repository/tag"
	"orchard/ui/screens/repository/workflow"
)

// Screen is one repository in depth: its header and a tab for each
// area of work.
type Screen struct {
	env     *env.Env
	id      string
	header  *RepoHeader
	project *project.ProjectBar
	console *project.ConsolePanel
	tabs    *components.TabStrip
	views   []repoView
	stage   *giode.TransitionElement
}

// New creates the page. Create it once; Open shows a
// repository.
func New(e *env.Env) *Screen {
	s := &Screen{env: e}
	repoID := func() string { return s.id }
	s.project = project.NewProjectBar(e, repoID)
	s.console = project.NewConsolePanel(e, repoID)
	s.header = NewRepoHeader(e, repoID, s.project, s.console.Show)
	s.views = []repoView{
		history.New(e),
		changes.New(e),
		branch.New(e),
		tag.New(e),
		release.New(e),
		stash.New(e),
		remote.New(e),
		pull.New(e),
		workflow.New(e),
		insights.New(e),
		rewrite.New(e),
	}
	s.tabs = s.newTabs([]components.Tab{components.Tab{Label: "History", Icon: "history"}, components.Tab{Label: "Changes", Icon: "file", Count: func() int {
		if r := e.WS.Repo(s.id); r != nil {
			return r.Status.ChangeCount()
		}
		return 0
	}}, components.Tab{Label: "Branches", Icon: "branch"}, components.Tab{Label: "Tags", Icon: "tag"}, components.Tab{Label: "Releases", Icon: "release"}, components.Tab{Label: "Stashes", Icon: "stash"}, components.Tab{Label: "Remotes", Icon: "globe"}, components.Tab{Label: "Pull requests", Icon: "pull-request"}, components.Tab{Label: "Workflows", Icon: "workflow"}, components.Tab{Label: "Insights", Icon: "chart"}, components.Tab{Label: "Rewrite", Icon: "scissors"}})
	s.stage = s.newStage()
	return s
}

// Open shows a repository, reloading the active tab.
func (s *Screen) Open(id string) {
	s.id = id
	if r := s.env.WS.Repo(id); r != nil {
		s.env.WS.Refresh(id)
		s.project.Detect(r)
		s.views[s.tabs.Active()].Open(r)
	}
}

func (s *Screen) switchTab(i int) {
	if r := s.env.WS.Repo(s.id); r != nil {
		s.views[i].Open(r)
	}
	s.stage.Hidden()
	s.stage.Show()
}

func (s *Screen) layoutView(gtx giode.Context) giode.Dimensions {
	return s.views[s.tabs.Active()].Layout(gtx)
}

// Layout draws the page.
func (s *Screen) Layout(gtx giode.Context) giode.Dimensions {
	if s.env.WS.Repo(s.id) == nil {
		return repositoryNotFound().Layout(gtx)
	}
	return s.view().Layout(gtx)
}
