package changes

import (
	"context"
	"slices"

	"orchard/internal/core"
	"orchard/internal/gitx"
)

// fileSel identifies the file whose diff is shown.
type fileSel struct {
	change gitx.FileChange
	staged bool
}

// Open shows a repository's changes.
func (v *View) Open(r *core.RepoState) {
	if v.repoID != r.ID {
		v.selected, v.lines = nil, nil
		v.diff.SetLines(nil)
		v.message.SetText("")
		v.confirm.Close()
	}
	v.repoID = r.ID
	v.env.WS.Refresh(r.ID)
}

func (v *View) repo() *core.RepoState {
	if r := v.env.WS.Repo(v.repoID); r != nil {
		return r
	}
	return &core.RepoState{}
}

func (v *View) show(c gitx.FileChange, staged bool) {
	if v.selected == nil || v.selected.change.Path != c.Path || v.selected.staged != staged {
		v.lines = nil // another file: its diff starts at the top
	}
	v.selected = &fileSel{change: c, staged: staged}
	path := v.repo().Path
	core.Query(v.env.WS, func(ctx context.Context) ([]gitx.DiffLine, error) {
		return gitx.FileDiff(ctx, path, c, staged)
	}, func(lines []gitx.DiffLine, err error) {
		if err != nil {
			v.env.Fail("Loading diff", err)
			return
		}
		same := v.selected != nil && v.selected.change.Path == c.Path && v.selected.staged == staged
		if same && !slices.Equal(lines, v.lines) {
			v.lines = lines
			v.diff.SetLines(lines)
		}
	})
}

// resync follows a fresh status: the open file's diff reloads (it may
// have been edited), and a file that's no longer changed closes.
func (v *View) resync() {
	if v.selected == nil {
		return
	}
	st := v.repo().Status
	lists := [][]gitx.FileChange{st.Unstaged, st.Untracked, st.Conflicted}
	if v.selected.staged {
		lists = [][]gitx.FileChange{st.Staged}
	}
	for _, list := range lists {
		for _, c := range list {
			if c.Path == v.selected.change.Path {
				v.show(c, v.selected.staged)
				return
			}
		}
	}
	v.selected, v.lines = nil, nil
	v.diff.SetLines(nil)
}
