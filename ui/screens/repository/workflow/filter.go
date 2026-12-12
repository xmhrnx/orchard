package workflow

import (
	"strings"

	"orchard/internal/forge"
)

func (v *View) allIDs() []string {
	ids := make([]string, len(v.data.runs))
	for i, r := range v.data.runs {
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

func (v *View) filterRuns() {
	q := strings.ToLower(strings.TrimSpace(v.search.Query()))
	mode := v.filter.Selected()
	v.shown = v.shown[:0]
	for _, r := range v.data.runs {
		switch {
		case mode == 1 && !r.State.Active(),
			mode == 2 && r.State != forge.RunFailed,
			mode == 3 && r.State != forge.RunSucceeded:
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(r.Title+" "+r.Workflow+" "+r.Branch+" "+r.Actor), q) {
			v.shown = append(v.shown, r)
		}
	}
	v.selectAll.SetChecked(v.sel.AllOf(v.shownIDs()))
}
