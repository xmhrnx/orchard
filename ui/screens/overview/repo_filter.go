// Package overview lists and manages tracked repositories.
package overview

import (
	"strings"

	"orchard/internal/core"
	"orchard/ui/components"
	"orchard/ui/theme"
)

// repoFilter is which repositories the overview shows.
type repoFilter int

const (
	filterAll repoFilter = iota
	filterClean
	filterChanged
	filterBehind
	filterAhead
	filterIssues
)

// filters labels the choices with the colours the trees use.
func (s *Screen) filters() []components.Filter {
	count := func(f repoFilter) func() int { return func() int { return s.counts[f] } }
	return []components.Filter{
		filterAll:     {Label: "All", Count: count(filterAll)},
		filterClean:   {Label: "Clean", Color: theme.Success, Count: count(filterClean)},
		filterChanged: {Label: "Changed", Color: theme.Warning, Count: count(filterChanged)},
		filterBehind:  {Label: "To pull", Color: theme.Info, Count: count(filterBehind)},
		filterAhead:   {Label: "To push", Color: theme.Accent, Count: count(filterAhead)},
		filterIssues:  {Label: "Issues", Color: theme.Danger, Count: count(filterIssues)},
	}
}

// includes reports whether a repository is in the state f stands for.
func (f repoFilter) includes(r *core.RepoState) bool {
	st := r.Status
	switch f {
	case filterClean:
		return components.IsClean(r)
	case filterChanged:
		return st.Dirty()
	case filterBehind:
		return st.Behind > 0
	case filterAhead:
		return st.Ahead > 0
	case filterIssues:
		return r.Err != nil || (r.Loaded && st.Upstream == "" && !st.Detached) || st.HasConflicts()
	default:
		return true
	}
}

// matchesQuery reports whether query, lower case, is in what a row shows.
func matchesQuery(r *core.RepoState, query string) bool {
	return query == "" || strings.Contains(strings.ToLower(r.Name+" "+r.Path+" "+r.Status.Branch+" "+r.Group), query)
}
