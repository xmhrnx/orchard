package overview

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
)

// repoListItem is a row of the overview list: a section header or a
// repository.
type repoListItem struct {
	section *core.RepoSection
	repo    *core.RepoState
}

func (s *Screen) allIDs() []string {
	var ids []string
	for _, r := range s.env.WS.Repos() {
		ids = append(ids, r.ID)
	}
	return ids
}

func (s *Screen) visibleIDs() []string {
	ids := make([]string, len(s.rows))
	for i, r := range s.rows {
		ids[i] = r.ID
	}
	return ids
}

// collectRows applies the filter and search, and counts what every
// filter would show.
func (s *Screen) collectRows() {
	f, query := repoFilter(s.filter.Active()), strings.ToLower(strings.TrimSpace(s.search.Query()))
	s.rows, s.counts = s.rows[:0], [filterIssues + 1]int{}
	clear(s.lit)
	for _, r := range s.env.WS.Repos() {
		if !matchesQuery(r, query) {
			continue
		}
		for i := range s.counts {
			if repoFilter(i).includes(r) {
				s.counts[i]++
			}
		}
		if f.includes(r) {
			s.rows = append(s.rows, r)
			s.lit[r.ID] = true
		}
	}
	s.sel.Retain(s.allIDs())
	s.selectAll.SetChecked(s.sel.AllOf(s.visibleIDs()))
}

// buildItems lays the filtered repositories out in sections, leaving out
// the rows of folded sections.
func (s *Screen) buildItems() {
	// Sections reshuffle as remotes are read; a list showing its top
	// stays at the top rather than following the row it showed first.
	first, _ := s.list.VisibleRange()
	atTop := first <= 0
	before := ""
	if len(s.items) > 0 {
		before = fmt.Sprint(s.itemKey(0))
	}
	defer func() {
		if atTop && len(s.items) > 0 && fmt.Sprint(s.itemKey(0)) != before {
			s.list.ScrollToKey(s.itemKey(0), giode.LazyAlignStart)
		}
	}()
	by := core.GroupBy(s.env.WS.Settings().GroupBy)
	s.items = s.items[:0]
	for _, sec := range core.Sections(s.rows, by) {
		if by != core.GroupByNone {
			s.items = append(s.items, repoListItem{section: &sec})
			if s.collapsed[sec.Key] {
				continue
			}
		}
		for _, r := range sec.Repos {
			s.items = append(s.items, repoListItem{repo: r})
		}
	}
}

func (s *Screen) itemKey(i int) any {
	if it := s.items[i]; it.section != nil {
		return "section:" + it.section.Key
	}
	return s.items[i].repo.ID
}
