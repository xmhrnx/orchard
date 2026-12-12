package release

import (
	"strings"

	"orchard/internal/forge"
	"orchard/ui/components"
)

func (v *View) allIDs() []string {
	ids := make([]string, len(v.data.releases))
	for i, r := range v.data.releases {
		ids[i] = r.ID
	}
	return ids
}

func (v *View) shownIDs() []string {
	ids := make([]string, len(v.shown))
	for i, r := range v.shown {
		ids[i] = r.ID
	}
	return ids
}

func (v *View) query() string {
	return strings.ToLower(strings.TrimSpace(v.search.Query()))
}

func matchesRelease(r forge.Release, q string) bool {
	return q == "" || strings.Contains(strings.ToLower(r.Tag+" "+r.Name), q)
}

func (v *View) filter() {
	q := v.query()
	v.shown = v.shown[:0]
	for _, r := range v.data.releases {
		if matchesRelease(r, q) {
			v.shown = append(v.shown, r)
		}
	}
	v.selectAll.SetChecked(v.sel.AllOf(v.shownIDs()))
}

// summary counts the releases and, where the service counts them,
// their downloads.
func (v *View) summary() string {
	s := components.Plural(len(v.data.releases), "release", "releases")
	total := 0
	for _, r := range v.data.releases {
		total += r.Downloads()
	}
	if total > 0 {
		s += " · " + components.Count(total) + " downloads"
	}
	return s
}
