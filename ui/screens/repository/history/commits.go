package history

import (
	"context"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/internal/graph"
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

// Open loads the history of a repository.
func (v *View) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.selected = ""
		v.panel.Clear()
		v.data, v.arrived, v.index = historyData{}, nil, nil
		v.shown++
	}
	v.repo = r
	v.load()
}

func (v *View) load() {
	load := v.loads.Next()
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
		return historyData{commits: commits, layout: graph.Compute(nodes)}, nil
	}, func(d historyData, err error) {
		if !v.loads.Current(load) || v.repo == nil || v.repo.ID != repoID {
			return
		}
		v.loading = false
		if err != nil {
			v.env.Fail("Loading history", err)
			return
		}
		d.head = v.repo.Status.Head
		v.show(d)
	})
}

// show puts a freshly loaded history on screen. Commits that weren't
// there before are marked (until more arrive), and a list that was
// showing its top stays at the top, so what a pull brought in is in
// view rather than above it.
func (v *View) show(d historyData) {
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
func (v *View) filter() {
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

// indexOf finds a commit in the loaded history, or -1.
func (v *View) indexOf(hash string) int {
	if i, ok := v.index[hash]; ok {
		return i
	}
	return -1
}
