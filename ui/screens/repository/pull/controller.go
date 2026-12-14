package pull

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
)

// View lists a repository's open pull (or merge) requests on its
// hosting service and closes or merges many at once.
type View struct {
	fresh     env.Freshness
	gen       env.Generation
	env       *env.Env
	repo      *core.RepoState
	account   forge.Account
	slug      string
	linked    bool
	loading   bool
	loadErr   error
	pulls     []forge.PullRequest
	sel       *components.Selection
	selectAll *checkbox.Checkbox
	list      *giode.LazyListElement
	bulk      *components.BulkBar
	reload    *components.IconAction
	connect   *giode.ButtonElement
	retry     *giode.ButtonElement
	confirm   *components.ConfirmDialog
}

func (v *View) handleSelectAllChange(on bool) { v.sel.SetAll(v.keys(), on) }

func (v *View) handleConnect() { v.env.Nav.Open(env.PageAccounts) }

func (v *View) listCount() int { return len(v.pulls) }

func (v *View) listKey(i int) any { return v.pulls[i].Number }

func (v *View) listItem(i int) giode.Element { return v.row(v.pulls[i]) }

func (v *View) handleMerge() { v.confirmBulk(true) }

func (v *View) handleClose() { v.confirmBulk(false) }

// New creates the view. Create it once.
func New(e *env.Env) *View {
	v := &View{env: e, sel: components.NewSelection(), confirm: confirm()}
	v.bindControls()
	return v
}

func (v *View) body() giode.Element {
	switch {
	case !v.linked:
		host := "this repository's host"
		if loc, ok := forge.ParseRemote(v.repo.Origin); ok {
			host = loc.Host
		}
		return v.emptyState(host)
	case v.loading && len(v.pulls) == 0:
		return bodyBox()
	case v.loadErr != nil && len(v.pulls) == 0:
		return v.failedToLoadRequests()
	case len(v.pulls) == 0:
		return noOpenRequests()
	}
	return v.bodyView()
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	if v.linked && !v.loading && v.fresh.Stale(v.repo, env.HostedEvery) {
		v.load()
	}
	v.selectAll.SetChecked(v.sel.AllOf(v.keys()))
	return v.view().Layout(gtx)
}
