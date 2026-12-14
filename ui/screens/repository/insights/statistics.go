package insights

import (
	"github.com/xmhrnx/giode/v2"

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
			facts = append(facts, overviewFact(icon, text))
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
		fact("commit", components.Plural(o.Commits, "commit", "commits"))
	}
	if !o.Created.IsZero() {
		fact("sparkle", "Created "+components.Ago(o.Created))
	}
	if !o.Pushed.IsZero() {
		fact("push", "Last push "+components.Ago(o.Pushed))
	}
	fact("globe", o.Homepage)
	pills := make([]giode.Element, len(o.Topics))
	for i, t := range o.Topics {
		pills[i] = topicPill(t)
	}
	return overviewFactsView(o, pills, facts)
}

// CommunityCard shows GitHub's community health score and which of the
// recommended project files exist.
func CommunityCard(c *forge.Community) giode.Element {
	rows := []giode.Element{
		communityHeading(c),
		communityHealth(c),
	}
	for _, f := range c.Files {
		icon, color, state := "check", theme.Primary, "present"
		if !f.Present {
			icon, color, state = "minus", theme.Faint, "missing"
		}
		rows = append(rows, communityFileRow(icon, color, f, state))
	}
	return communityCardView(rows)
}

// rankRow is one entry of a ranking: what, how many, and the value as
// shown.
type rankRow struct {
	label string
	value string
	n     int
}

// RankingCard lists entries with bars relative to the largest:
// contributors by commits, releases by downloads, sites by visitors.
func RankingCard(title, summary string, rows []rankRow, empty string) giode.Element {
	top := 0
	for _, r := range rows {
		top = max(top, r.n)
	}
	body := []giode.Element{
		rankingCardRow(title, summary),
	}
	if len(rows) == 0 {
		body = append(body, rankingCardText(empty))
	}
	for _, r := range rows {
		share := 0.0
		if top > 0 {
			share = float64(r.n) / float64(top)
		}
		body = append(body, rankingCardShareBar(r, share))
	}
	return rankingCardView(body)
}
