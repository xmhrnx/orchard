package workflow

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/theme"
)

func (v *View) body() giode.Element {
	switch {
	case !v.linked:
		host := "this repository's host"
		if loc, ok := forge.ParseRemote(v.repo.Origin); ok {
			host = loc.Host
		}
		return v.emptyState(host)
	case !v.supported:
		return v.unavailableCI()
	case v.loadErr != nil:
		return v.failedToLoadWorkflowRuns()
	case v.loading && len(v.data.runs) == 0:
		return runListBodyBox()
	case len(v.data.runs) == 0:
		return runListNoRunsYet()
	case len(v.shown) == 0:
		return runListNothingMatches()
	}
	return v.bodyView()
}

func (v *View) row(r forge.WorkflowRun) giode.Element {
	return v.rowView(r, func() giode.Element {
		meta := []string{r.Workflow, fmt.Sprintf("#%d", r.Number)}
		for _, part := range []string{r.Event, r.Branch, shortHash(r.Commit), r.Actor} {
			if part != "" {
				meta = append(meta, part)
			}
		}
		title := r.Title
		if title == "" {
			title = r.Workflow
		}
		return runRowContent(r, title, meta, []components.MenuItem{components.MenuItem{Icon: "external", Label: "Open in browser", Run: func() { v.env.OpenURL(r.WebURL) }}, components.MenuItem{Icon: "copy", Label: "Copy link", Run: func() { v.env.Copy("Link", r.WebURL) }}, components.MenuSeparator, components.MenuItem{Icon: "fetch", Label: "Re-run", Run: func() { v.confirmBulk(actRerun, []string{r.ID}) }}, components.MenuItem{Icon: "stop", Label: "Cancel", Run: func() { v.confirmBulk(actCancel, []string{r.ID}) }}, components.MenuItem{Icon: "trash", Label: "Delete", Run: func() { v.confirmBulk(actDelete, []string{r.ID}) }}})
	})
}

func runColor(s forge.RunState) giode.Color {
	switch s {
	case forge.RunSucceeded:
		return theme.Success
	case forge.RunFailed:
		return theme.Danger
	case forge.RunRunning:
		return theme.Info
	case forge.RunWaiting:
		return theme.Warning
	}
	return theme.Muted
}

func shortHash(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}
