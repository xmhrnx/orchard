package screens

import (
	"context"
	"fmt"
	"strings"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/toggle"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/internal/graph"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// historyLimit bounds how many commits the graph loads.
const historyLimit = 3000

// historyData is a loaded history with its graph layout.
type historyData struct {
	commits []gitx.Commit
	layout  graph.Layout
	head    string
}

// historyFilter is what the visible rows were last computed from.
type historyFilter struct {
	query   string
	shown   int // which load of the history
	applied bool
}

// HistoryView is the commit tree: every branch's history drawn as
// lanes, searchable, with the selected commit's details beside it.
type HistoryView struct {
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

// NewHistoryView creates the view. Create it once.
func NewHistoryView(e *env.Env) *HistoryView {
	v := &HistoryView{env: e}
	v.search = components.NewSearchBox("Search subject, author or hash")
	v.all = giode.Input.Switch("All branches", giode.Styles{FontSize: 12.5, Color: theme.Muted}).OnChange(func(bool) { v.load() })
	v.all.SetChecked(true)
	v.reload = components.NewIconAction("fetch", "Reload", func() { v.load() })
	v.panel = NewCommitPanel(e, func() { v.load() }, func() { v.selected = "" })
	v.list = giode.LazyList(
		func() int { return len(v.visible) },
		func(i int) any { return v.data.commits[v.visible[i]].Hash },
		func(i int) giode.Element { return v.row(v.visible[i]) },
		giode.Styles{ScrollBar: giode.ScrollBar{Width: 6, AutoHide: true, TrackColor: "transparent"}},
	)
	return v
}

// Open loads the history of a repository.
func (v *HistoryView) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.selected = ""
		v.panel.Clear()
		v.data, v.arrived, v.index = historyData{}, nil, nil
		v.shown++
	}
	v.repo = r
	v.load()
}

func (v *HistoryView) load() {
	if v.repo == nil {
		return
	}
	path, all, repoID := v.repo.Path, v.all.Checked(), v.repo.ID
	v.loading, v.revision = true, v.repo.Revision
	core.Query(v.env.WS, func(ctx context.Context) (historyData, error) {
		commits, err := gitx.Log(ctx, path, gitx.LogOptions{Limit: historyLimit, All: all})
		if err != nil {
			return historyData{}, err
		}
		nodes := make([]graph.Node, len(commits))
		for i, c := range commits {
			nodes[i] = graph.Node{Hash: c.Hash, Parents: c.Parents}
		}
		// Without the status the commits still show; only the marker
		// for the current branch is missing.
		d := historyData{commits: commits, layout: graph.Compute(nodes)}
		if st, err := gitx.ReadStatus(ctx, path); err == nil {
			d.head = st.Head
		}
		return d, nil
	}, func(d historyData, err error) {
		if v.repo == nil || v.repo.ID != repoID {
			return
		}
		v.loading = false
		if err != nil {
			v.env.Fail("Loading history", err)
			return
		}
		v.show(d)
	})
}

// show puts a freshly loaded history on screen. Commits that weren't
// there before are marked (until more arrive), and a list that was
// showing its top stays at the top, so what a pull brought in is in
// view rather than above it.
func (v *HistoryView) show(d historyData) {
	first, _ := v.list.VisibleRange()
	atTop := first <= 0
	if len(v.data.commits) > 0 {
		known := make(map[string]bool, len(v.data.commits))
		for _, c := range v.data.commits {
			known[c.Hash] = true
		}
		added := map[string]bool{}
		for _, c := range d.commits {
			if !known[c.Hash] {
				added[c.Hash] = true
			}
		}
		// A reload that brings nothing new keeps the last marks.
		if len(added) > 0 {
			v.arrived = added
		}
	}
	v.data = d
	v.shown++
	v.index = make(map[string]int, len(d.commits))
	for i, c := range d.commits {
		v.index[c.Hash] = i
	}
	if atTop && len(d.commits) > 0 {
		v.list.ScrollToKey(d.commits[0].Hash, giode.LazyAlignStart)
	}
}

// filter works out the visible rows, again only when the query or the
// history changed: a history holds thousands of commits.
func (v *HistoryView) filter() {
	q := strings.ToLower(strings.TrimSpace(v.search.Query()))
	key := historyFilter{query: q, shown: v.shown, applied: true}
	if key == v.filtered {
		return
	}
	v.filtered = key
	v.visible = v.visible[:0]
	for i, c := range v.data.commits {
		if q == "" || strings.Contains(strings.ToLower(c.Subject+" "+c.Author+" "+c.Hash), q) {
			v.visible = append(v.visible, i)
		}
	}
}

func (v *HistoryView) row(i int) giode.Element {
	hash := v.data.commits[i].Hash
	return giode.Keyed("history-row", hash, func() *giode.PressableElement {
		return giode.Pressable(func(s giode.PressState) giode.Element {
			idx := v.indexOf(hash)
			if idx < 0 {
				return giode.Box(giode.Styles{})
			}
			c := v.data.commits[idx]
			row, lanes := v.data.layout.Rows[idx], v.data.layout.Lanes
			if v.search.Query() != "" {
				row, lanes = graph.Row{Color: row.Color}, 1
			}
			return components.CommitRow(c, row, lanes, components.CommitRowState{
				Head: c.Hash == v.data.head, Selected: v.selected == hash, Hovered: s.Hovered, Compact: v.selected != "",
				New: v.arrived[hash],
			})
		}).Label(v.data.commits[i].Subject).OnClick(func(giode.ClickEvent) {
			idx := v.indexOf(hash)
			if idx < 0 {
				return
			}
			v.selected = hash
			v.panel.Show(v.repo, v.data.commits[idx])
		})
	})
}

// indexOf finds a commit in the loaded history, or -1.
func (v *HistoryView) indexOf(hash string) int {
	if i, ok := v.index[hash]; ok {
		return i
	}
	return -1
}

func (v *HistoryView) listPane() giode.Element {
	if len(v.data.commits) == 0 {
		if v.loading {
			return giode.Box(giode.Styles{Width: -1, Padding: giode.UniformInset(40), Justify: giode.JustifyCenter},
				giode.Spinner(giode.Styles{Width: 28, Height: 28, Color: theme.Primary}))
		}
		return components.EmptyState("history", "No commits yet", "Make the first commit from the Changes tab.", nil)
	}
	return giode.Box(giode.Styles{Width: -1, Height: -1, Padding: giode.UniformInset(6)}, v.list)
}

// Layout draws the view.
func (v *HistoryView) Layout(gtx giode.Context) giode.Dimensions {
	if v.repo != nil && v.repo.Revision != v.revision && !v.loading {
		v.load() // a pull, fetch, commit or checkout changed the history
	}
	v.filter()
	count := fmt.Sprintf("%d commits", len(v.visible))
	if len(v.data.commits) == historyLimit {
		count = fmt.Sprintf("latest %d commits", historyLimit)
	}
	list := components.FilledFrame(giode.Styles{FlexGrow: 1, Height: -1, Padding: giode.UniformInset(0)}, v.listPane())
	body := []giode.Element{list}
	if v.selected != "" {
		body = append(body, v.panel)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Gap: 12},
		giode.Row(giode.Styles{Width: -1, Gap: 12, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{Width: 340}, v.search),
			giode.Box(giode.Styles{Width: 150}, v.all),
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(count, theme.Caption)),
			v.reload,
		),
		giode.Row(giode.Styles{Width: -1, FlexGrow: 1, Gap: 14, Wrap: giode.WrapNoWrap}, body...),
	).Layout(gtx)
}
