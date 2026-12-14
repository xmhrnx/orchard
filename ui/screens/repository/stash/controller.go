package stash

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/env"
)

// View manages the stash stack: shelve work, bring it back, or
// throw it away.
type View struct {
	fresh   env.Freshness
	gen     env.Generation
	env     *env.Env
	repo    *core.RepoState
	stashes []gitx.Stash
	list    *scroll.Scroll
	save    *giode.ButtonElement
	prompt  *components.PromptDialog
	confirm *components.ConfirmDialog
}

// New creates the view. Create it once.
func New(e *env.Env) *View {
	v := &View{env: e, prompt: prompt(), confirm: confirm()}
	v.bindControls()
	return v
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	if v.fresh.Stale(v.repo, 0) {
		v.load()
	}

	return v.view().Layout(gtx)
}
