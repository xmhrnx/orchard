package history

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"orchard/internal/core"
	"orchard/ui/components"
	"orchard/ui/env"
)

// View is the commit tree: every branch's history drawn as
// lanes, searchable, with the selected commit's details beside it.
type View struct {
	loads    env.Generation
	env      *env.Env
	repo     *core.RepoState
	data     historyData
	loading  bool
	revision int
	shown    int
	arrived  map[string]bool
	index    map[string]int
	filtered historyFilter
	visible  []int
	selected string
	search   *components.SearchBox
	all      *toggle.Switch
	reload   *components.IconAction
	list     *giode.LazyListElement
	panel    *CommitPanel
}

func (v *View) handleAllChange(bool) { v.load() }

func (v *View) listCount() int { return len(v.visible) }

func (v *View) listKey(i int) any { return v.data.commits[v.visible[i]].Hash }

func (v *View) listItem(i int) giode.Element { return v.row(v.visible[i]) }

// New creates the view. Create it once.
func New(e *env.Env) *View {
	v := &View{env: e}
	v.bindControls()
	v.all.SetChecked(true)
	v.reload = v.newReload()
	v.panel = NewCommitPanel(e, func() { v.load() }, func() { v.selected = "" })
	v.list = v.newList()
	return v
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	if v.repo != nil && v.repo.Revision != v.revision && !v.loading {
		v.load() // a pull, fetch, commit or checkout changed the history
	}
	v.filter()
	count := fmt.Sprintf("%d commits", len(v.visible))
	if len(v.data.commits) == historyLimit {
		count = fmt.Sprintf("latest %d commits", historyLimit)
	}

	return v.view(count).Layout(gtx)
}
