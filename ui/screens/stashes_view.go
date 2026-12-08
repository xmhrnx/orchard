package screens

import (
	"context"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// StashesView manages the stash stack: shelve work, bring it back, or
// throw it away.
type StashesView struct {
	fresh   freshness
	gen     generation
	env     *env.Env
	repo    *core.RepoState
	stashes []gitx.Stash
	list    *scroll.Scroll
	save    *giode.ButtonElement
	prompt  *components.PromptDialog
	confirm *components.ConfirmDialog
}

// NewStashesView creates the view. Create it once.
func NewStashesView(e *env.Env) *StashesView {
	v := &StashesView{env: e, prompt: components.NewPromptDialog(), confirm: components.NewConfirmDialog()}
	v.list = giode.Scroll(v.rows, giode.Styles{ScrollBar: giode.ScrollBar{Width: 6, AutoHide: true, TrackColor: "transparent"}})
	v.save = components.Button("Stash changes", "stash", components.Primary, v.stash)
	return v
}

// Open loads a repository's stashes.
func (v *StashesView) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.stashes = nil
		v.prompt.Close()
		v.confirm.Close()
	}
	v.repo = r
	v.load()
}

func (v *StashesView) load() {
	tag := v.gen.next()
	v.fresh.mark(v.repo)
	path := v.repo.Path
	core.Query(v.env.WS, func(ctx context.Context) ([]gitx.Stash, error) {
		return gitx.Stashes(ctx, path)
	}, func(list []gitx.Stash, err error) {
		if !v.gen.current(tag) {
			return
		}
		v.env.Fail("Loading stashes", err)
		v.stashes = list
	})
}

// act runs a git action in repository id and reloads the stashes.
func (v *StashesView) act(id, busy, success string, fn func(ctx context.Context, path string) error) {
	v.env.WS.Do(id, busy, fn, func(err error) {
		v.env.Done(success, err)
		v.load()
	})
}

func (v *StashesView) stash() {
	id := v.repo.ID
	v.prompt.Ask("Stash changes", "A note to recognise it later (optional words help)", "half-done refactor", "WIP", "Stash", func(msg string) {
		v.act(id, "Stashing", "Changes stashed", func(ctx context.Context, path string) error { return gitx.SaveStash(ctx, path, msg) })
	})
}

func (v *StashesView) row(s gitx.Stash) giode.Element {
	return giode.Row(giode.Styles{
		Width: -1, Gap: 12, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap,
		Padding: giode.SymmetricInset(12, 10), BorderRadius: theme.Radius, Background: theme.Raised,
	},
		giode.Box(giode.Styles{Padding: giode.UniformInset(8), BorderRadius: 9, Background: theme.AccentSoft}, components.Glyph("stash", 16, theme.Accent)),
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 3},
			giode.Text(s.Message, theme.Ellipsis(theme.Strong)),
			giode.Text(s.Ref+" · "+components.Ago(s.When), theme.CodeDim),
		),
		components.RowMenu("stash", s.Ref+s.Message,
			components.MenuItem{Icon: "undo", Label: "Apply and drop (pop)", Run: func() {
				v.act(v.repo.ID, "Restoring", "Stash restored", func(ctx context.Context, path string) error { return gitx.ApplyStash(ctx, path, s.Index, true) })
			}},
			components.MenuItem{Icon: "copy", Label: "Apply and keep", Run: func() {
				v.act(v.repo.ID, "Applying", "Stash applied", func(ctx context.Context, path string) error { return gitx.ApplyStash(ctx, path, s.Index, false) })
			}},
			components.MenuSeparator,
			components.MenuItem{Icon: "trash", Label: "Drop", Run: func() {
				id := v.repo.ID
				v.confirm.Ask("Drop this stash?", "\""+s.Message+"\" will be deleted.", "Drop", true, func() {
					v.act(id, "Dropping", "Stash dropped", func(ctx context.Context, path string) error { return gitx.DropStash(ctx, path, s.Index) })
				})
			}},
		),
	)
}

func (v *StashesView) rows() giode.Element {
	rows := make([]giode.Element, len(v.stashes))
	for i, s := range v.stashes {
		rows[i] = v.row(s)
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 8}, rows...)
}

// Layout draws the view.
func (v *StashesView) Layout(gtx giode.Context) giode.Dimensions {
	if v.fresh.stale(v.repo, 0) {
		v.load()
	}
	body := giode.Element(giode.Box(giode.Styles{Width: -1, Height: -1, Padding: giode.UniformInset(12)}, v.list))
	if len(v.stashes) == 0 {
		body = components.EmptyState("stash", "No stashes", "Stash shelves your uncommitted work so you can switch tasks with a clean tree.", nil)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Gap: 12},
		giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd}, v.save),
		components.ListFrame(body),
		v.prompt, v.confirm,
	).Layout(gtx)
}
