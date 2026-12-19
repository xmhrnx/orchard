package release

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/screens/repository/recreate"
)

// View lists a repository's releases on its hosting service:
// read the notes, download assets, create, publish drafts, and delete
// many releases at once, with or without their tags.
type View struct {
	recreate  recreate.Action
	fresh     env.Freshness
	loads     env.Generation
	env       *env.Env
	repo      *core.RepoState
	account   forge.Account
	slug      string
	linked    bool
	supported bool
	loading   bool
	loadErr   error
	data      releasesData
	shown     []forge.Release
	opened    string
	sel       *components.Selection
	search    *components.SearchBox
	selectAll *checkbox.Checkbox
	list      *giode.LazyListElement
	bulk      *components.BulkBar
	create    *giode.ButtonElement
	reload    *components.IconAction
	connect   *giode.ButtonElement
	retry     *giode.ButtonElement
	confirm   *components.ConfirmDialog
	dialog    *CreateDialog
	panel     *ReleasePanel
}

func (v *View) handleSelectAllChange(on bool) { v.sel.SetAll(v.shownIDs(), on) }

func (v *View) handleConnect() { v.env.Nav.Open(env.PageAccounts) }

func (v *View) listCount() int { return len(v.shown) }

func (v *View) listKey(i int) any { return v.shown[i].ID }

func (v *View) listItem(i int) giode.Element { return v.row(v.shown[i]) }

func (v *View) handleDelete() { v.confirmDelete(v.selected(), false) }

func (v *View) handleDeleteWithTags() { v.confirmDelete(v.selected(), true) }

// New creates the view. Create it once.
func New(e *env.Env) *View {
	v := &View{env: e, sel: components.NewSelection(), confirm: confirm()}
	v.bindSearchControls()
	v.dialog = NewCreateDialog(e, v.created)
	v.create = newCreate(func() {
		names := make([]string, 0, len(v.data.releases))
		for _, release := range v.data.releases {
			names = append(names, release.Tag)
		}
		v.dialog.Open(v.account, v.slug, v.repo.Status.Branch, v.repo.Path, v.repo.Origin != "", v.data.caps, names)
	})
	v.panel = NewReleasePanel(e, ReleaseActions{
		Publish:  v.publish,
		Recreate: v.recreateRelease,
		Delete:   func(r forge.Release) { v.confirmDelete([]forge.Release{r}, false) },
		Close:    func() { v.opened = "" },
	})
	v.bindListControls()
	return v
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	if v.linked && !v.loading && v.fresh.Stale(v.repo, env.HostedEvery) {
		v.load()
	}
	v.filter()
	v.create.Disabled(v.loading && len(v.data.releases) == 0)
	return v.view().Layout(gtx)
}
