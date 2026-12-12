package overview

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/ui/components"
)

// repoListItem is a row of the overview list: a section header or a
// repository card.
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

func (s *Screen) collectRows() {
	f := repoFilter(s.filter.Selected())
	s.rows = s.rows[:0]
	for _, r := range s.env.WS.Repos() {
		if f.matches(r, s.search.Query()) {
			s.rows = append(s.rows, r)
		}
	}
	s.sel.Retain(s.allIDs())
	s.selectAll.SetChecked(s.sel.AllOf(s.visibleIDs()))
}

// buildItems lays the filtered repositories out in sections, leaving out
// the cards of folded sections.
func (s *Screen) buildItems() {
	// Sections reshuffle as remotes are read; a list showing its top
	// stays at the top rather than following the card it showed first.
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

// repoSummary is the one-line state of the whole orchard.
func repoSummary(repos []*core.RepoState) string {
	if len(repos) == 0 {
		return "Everything you grow, in one place."
	}
	var behind, dirty, ahead int
	for _, r := range repos {
		if r.Status.Behind > 0 {
			behind++
		}
		if r.Status.Dirty() {
			dirty++
		}
		if r.Status.Ahead > 0 {
			ahead++
		}
	}
	parts := []string{components.Plural(len(repos), "repository", "repositories")}
	if behind > 0 {
		parts = append(parts, fmt.Sprintf("%d need updating", behind))
	}
	if dirty > 0 {
		parts = append(parts, fmt.Sprintf("%d with local changes", dirty))
	}
	if ahead > 0 {
		parts = append(parts, fmt.Sprintf("%d with unpushed commits", ahead))
	}
	if len(parts) == 1 {
		parts = append(parts, "all up to date")
	}
	return strings.Join(parts, " · ")
}
