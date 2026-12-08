package screens

import (
	"github.com/xmhrnx/giode"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/theme"
)

// OverviewFacts is the repository's description, topics and facts:
// visibility, license, default branch, size, age and last push.
func OverviewFacts(o forge.Overview) giode.Element {
	var facts []giode.Element
	fact := func(icon, text string) {
		if text != "" {
			facts = append(facts, giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
				components.Glyph(icon, 13, theme.Muted), giode.Text(text, theme.Caption)))
		}
	}
	visibility := "Public"
	if o.Private {
		visibility = "Private"
	}
	if o.Archived {
		visibility += ", archived"
	}
	if o.Fork {
		visibility += " fork"
	}
	fact("lock", visibility)
	if o.License != "" {
		fact("file", o.License+" license")
	}
	fact("branch", o.DefaultBranch)
	if o.SizeKB > 0 {
		fact("layers", components.Size(o.SizeKB<<10))
	}
	if o.HasCommits {
		fact("commit", count(o.Commits, "commit", "commits"))
	}
	if !o.Created.IsZero() {
		fact("sparkle", "Created "+components.Ago(o.Created))
	}
	if !o.Pushed.IsZero() {
		fact("push", "Last push "+components.Ago(o.Pushed))
	}
	fact("globe", o.Homepage)
	kids := []giode.Element{}
	if o.Description != "" {
		kids = append(kids, giode.Text(o.Description, giode.Styles{FontSize: 14, Color: theme.Text, MaxWidth: 900}))
	}
	if len(o.Topics) > 0 {
		pills := make([]giode.Element, len(o.Topics))
		for i, t := range o.Topics {
			pills[i] = components.Pill("", t, theme.Primary, theme.PrimarySoft)
		}
		kids = append(kids, giode.Row(giode.Styles{Width: -1, Gap: 6}, pills...))
	}
	kids = append(kids, giode.Row(giode.Styles{Width: -1, Gap: 18, Align: giode.AlignCenter}, facts...))
	return giode.Stack(giode.Styles{Width: -1, Gap: 10, Padding: giode.Inset{Left: 4, Right: 4}}, kids...)
}
