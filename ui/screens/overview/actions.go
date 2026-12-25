package overview

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/ui/components"
)

func (s *Screen) repoActions() *components.RepoActions {
	e := s.env
	path := func(id string) string {
		if r := e.WS.Repo(id); r != nil {
			return r.Path
		}
		return ""
	}
	return &components.RepoActions{
		Open:     e.Nav.OpenRepo,
		Pull:     func(id string) { s.runOn(core.OpPull, []string{id}) },
		Fetch:    func(id string) { s.runOn(core.OpFetch, []string{id}) },
		Push:     func(id string) { s.runOn(core.OpPush, []string{id}) },
		Reveal:   func(id string) { e.Reveal(path(id)) },
		Terminal: func(id string) { e.Terminal(path(id)) },
		CopyPath: func(id string) { e.Copy("Path", path(id)) },
		TogglePin: func(id string) {
			if r := e.WS.Repo(id); r != nil {
				e.Fail("Pinning", e.WS.SetPinned(id, !r.Pinned))
			}
		},
		Remove: func(id string) { s.confirmRemove([]string{id}) },
	}
}

func (s *Screen) runOn(op core.Operation, ids []string) {
	if len(ids) == 0 {
		return
	}
	s.env.WS.Run(op, ids, s.env.Report)
}

func (s *Screen) addFolder() {
	s.env.PickFolder("Add a repository", s.env.WS.Settings().CloneDir, func(dir string) {
		s.env.WS.AddPaths([]string{dir}, func(added int, err error) {
			switch {
			case err != nil:
				s.env.Fail("Adding", err)
			case added == 0:
				s.env.Toasts.Show(giode.ToastInfo, "That repository is already in your orchard")
			default:
				s.env.Toasts.Show(giode.ToastSuccess, "Repository added")
			}
		})
	})
}

func (s *Screen) scanFolder() {
	s.env.PickFolder("Find repositories in…", "", func(dir string) { s.scan.Start(dir) })
}

func (s *Screen) groupSelected() {
	ids := s.sel.Keys()
	s.prompt.Ask("Group repositories", "Group name (leave the same name to add more)", "e.g. Work, Clients, Dotfiles", "", "Group", func(name string) {
		s.env.Fail("Grouping", s.env.WS.SetGroup(name, ids...))
	})
}

func (s *Screen) confirmRemove(ids []string) { s.remove.Ask(ids) }
