package overview

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"

	"orchard/internal/core"
	"orchard/internal/store"
	"orchard/ui/components"
	"orchard/ui/env"
)

// groupByOptions pairs the grouping choices with their labels.
var groupByOptions = []struct {
	by    core.GroupBy
	label string
}{
	{core.GroupByHost, "By host"},
	{core.GroupByGroup, "By group"},
	{core.GroupByNone, "No grouping"},
}

// Screen is the overview of every tracked repository: the treeline,
// filters that count each state, and the list with bulk controls.
type Screen struct {
	env        *env.Env
	sel        *components.Selection
	search     *components.SearchBox
	filter     *components.FilterBar
	counts     [filterIssues + 1]int
	trees      *components.Treeline
	lit        map[string]bool
	narrow     bool // too narrow for one row of controls
	selectAll  *checkbox.Checkbox
	list       *giode.LazyListElement
	rows       []*core.RepoState
	items      []repoListItem
	collapsed  map[string]bool
	groupBy    *dropdown.Select
	actions    *components.RepoActions
	bulk       *components.BulkBar
	scan       *ScanDialog
	prompt     *components.PromptDialog
	remove     *RemoveReposDialog
	add        *giode.ButtonElement
	scanBtn    *giode.ButtonElement
	fetchAll   *giode.ButtonElement
	updateAll  *giode.ButtonElement
	addFirst   *giode.ButtonElement
	cloneFirst *giode.ButtonElement
}

func (s *Screen) handleSelectAllChange(on bool) { s.sel.SetAll(s.visibleIDs(), on) }

func (s *Screen) listCount() int { return len(s.items) }

func (s *Screen) listKey(i int) any { return s.itemKey(i) }

func (s *Screen) handleFetchAll() { s.runOn(core.OpFetch, s.allIDs()) }

func (s *Screen) handleUpdateAll() { s.runOn(core.OpPull, s.allIDs()) }

func (s *Screen) handleCloneFirst() { s.env.Nav.Open(env.PageClone) }

func (s *Screen) handleUpdate() { s.runOn(core.OpPull, s.sel.Keys()) }

func (s *Screen) handleFetch() { s.runOn(core.OpFetch, s.sel.Keys()) }

func (s *Screen) handlePush() { s.runOn(core.OpPush, s.sel.Keys()) }

func (s *Screen) handleRemove() { s.confirmRemove(s.sel.Keys()) }

// New creates the overview. Create it once.
func New(e *env.Env) *Screen {
	s := &Screen{env: e, sel: components.NewSelection(), collapsed: map[string]bool{}, lit: map[string]bool{}}
	labels := make([]string, len(groupByOptions))
	current := 0
	for i, o := range groupByOptions {
		labels[i] = o.label
		if string(o.by) == e.WS.Settings().GroupBy {
			current = i
		}
	}
	s.groupBy = newGroupBy(labels, func(i int) {
		e.Fail("Saving settings", e.WS.UpdateSettings(func(st *store.Settings) { st.GroupBy = string(groupByOptions[i].by) }))
	})
	s.groupBy.SetSelected(current)
	s.bindSearchControls()
	s.trees = components.NewTreeline(e.WS.Repos, e.Nav.OpenRepo, func(r *core.RepoState) bool { return s.lit[r.ID] })
	s.scan = NewScanDialog(e)
	s.prompt = newPrompt()
	s.remove = NewRemoveReposDialog(e, func(ids []string) { s.sel.SetAll(ids, false) })
	s.actions = s.repoActions()
	s.bindListControls()
	return s
}

// Layout draws the screen.
func (s *Screen) Layout(gtx giode.Context) giode.Dimensions {
	s.narrow = gtx.Constraints.Max.X < gtx.Dp(1240)
	s.collectRows()
	s.buildItems()
	return s.view().Layout(gtx)
}
