package tag

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/screens/repository/recreate"
)

// View lists the tags here and on origin side by side, so a tag
// missing on either side shows, and deletes any number of them at once,
// locally or on the server too, in a single push.
type View struct {
	recreate  recreate.Action
	loads     env.Generation
	env       *env.Env
	repo      *core.RepoState
	local     []gitx.Tag
	remote    []gitx.RemoteTag
	remoteErr error
	checking  bool
	revision  int
	tags      []tagEntry
	shown     []tagEntry
	sel       *components.Selection
	search    *components.SearchBox
	selectAll *checkbox.Checkbox
	list      *giode.LazyListElement
	bulk      *components.BulkBar
	create    *giode.ButtonElement
	pushAll   *giode.ButtonElement
	fetchAll  *giode.ButtonElement
	reload    *components.IconAction
	prompt    *components.PromptDialog
	confirm   *components.ConfirmDialog
}

func (v *View) handleSelectAllChange(on bool) { v.sel.SetAll(v.shownNames(), on) }

func (v *View) handlePushAll() {
	v.act(v.repo.ID, "Pushing tags", "Tags pushed to origin", gitx.PushTags)
}

func (v *View) listCount() int { return len(v.shown) }

func (v *View) listKey(i int) any { return v.shown[i].Name }

func (v *View) listItem(i int) giode.Element { return v.row(v.shown[i]) }

func (v *View) handleDeleteLocally() { v.confirmDelete(false) }

func (v *View) handleDeleteEverywhere() { v.confirmDelete(true) }

// New creates the view. Create it once.
func New(e *env.Env) *View {
	v := &View{env: e, sel: components.NewSelection()}
	v.bindSearchControls()
	v.fetchAll = newFetchAll(func() {
		v.act(v.repo.ID, "Fetching tags", "Tags fetched from origin", func(ctx context.Context, path string) error {
			return gitx.FetchTags(ctx, path, "origin")
		})
	})
	v.bindListControls()
	return v
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	if v.repo != nil && v.repo.Revision != v.revision {
		v.load() // a fetch or pull just ran: show what it brought in
	}
	v.filter()

	return v.view().Layout(gtx)
}
