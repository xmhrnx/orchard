package screens

import (
	"context"
	"errors"
	"time"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// insightsRetry is how soon to ask again while the service is still
// computing statistics.
const insightsRetry = 6 * time.Second

// errNoInsights marks services without an insights API.
var errNoInsights = errors.New("no insights")

// InsightsView shows what the hosting service knows about a repository:
// stars, forks and watchers, views and clones, release downloads,
// commit activity, languages, contributors, referrers and community
// standards.
type InsightsView struct {
	fresh     freshness
	env       *env.Env
	repo      *core.RepoState
	account   forge.Account
	slug      string
	linked    bool
	supported bool
	loading   bool
	retrying  bool
	loadErr   error
	data      forge.Insights
	loaded    bool
	page      *scroll.Scroll
	traffic   *TrafficCard
	activity  *ActivityCard
	languages *LanguagesCard
	reload    *components.IconAction
	openWeb   *components.IconAction
	retry     *giode.ButtonElement
	connect   *giode.ButtonElement
}

// NewInsightsView creates the view. Create it once.
func NewInsightsView(e *env.Env) *InsightsView {
	v := &InsightsView{env: e, traffic: NewTrafficCard(), activity: NewActivityCard(), languages: NewLanguagesCard()}
	v.page = giode.Scroll(v.content, giode.Styles{ScrollBar: giode.ScrollBar{Width: 6, AutoHide: true, TrackColor: "transparent"}})
	v.reload = components.NewIconAction("fetch", "Reload", v.load)
	v.openWeb = components.NewIconAction("external", "Open on the web", func() {
		if u := v.data.Overview.WebURL; u != "" {
			e.OpenURL(u)
		}
	})
	v.retry = components.Button("Try again", "fetch", components.Secondary, v.load)
	v.connect = components.Button("Connect an account", "user", components.Primary, func() { e.Nav.Open(env.PageAccounts) })
	return v
}

// Open loads the insights of a repository.
func (v *InsightsView) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.show(forge.Insights{})
		v.loaded = false
	}
	v.repo = r
	v.account, v.slug, v.linked = v.env.WS.HostedRepo(r)
	v.supported = true
	v.load()
}

func (v *InsightsView) load() {
	if !v.linked {
		return
	}
	v.fresh.mark(v.repo)
	acc, slug, repoID := v.account, v.slug, v.repo.ID
	v.loading = true
	core.Query(v.env.WS, func(ctx context.Context) (forge.Insights, error) {
		client, err := v.env.WS.Client(acc)
		if err != nil {
			return forge.Insights{}, err
		}
		src, ok := forge.InsightsOf(client)
		if !ok {
			return forge.Insights{}, errNoInsights
		}
		return src.Insights(ctx, slug)
	}, func(d forge.Insights, err error) {
		if v.repo == nil || v.repo.ID != repoID {
			return
		}
		v.loading, v.loadErr = false, nil
		switch {
		case errors.Is(err, errNoInsights):
			v.supported = false
		case err != nil:
			v.loadErr = err
		default:
			v.show(d)
			v.loaded = true
			v.retryWhilePending(repoID)
		}
	})
}

func (v *InsightsView) show(d forge.Insights) {
	v.data = d
	v.traffic.Set(d.Traffic)
	v.activity.Set(d.Activity, d.ActivityPending)
	v.languages.Set(d.Languages)
}

// retryWhilePending asks again shortly while the service is still
// computing the activity statistics.
func (v *InsightsView) retryWhilePending(repoID string) {
	if !v.data.ActivityPending || v.retrying {
		return
	}
	v.retrying = true
	time.AfterFunc(insightsRetry, func() {
		v.env.App.Post(func() {
			v.retrying = false
			if v.repo != nil && v.repo.ID == repoID && !v.loading {
				v.load()
			}
		})
	})
}

// tiles are the headline numbers the service reports.
func (v *InsightsView) tiles() giode.Element {
	o, d := v.data.Overview, v.data
	tiles := []giode.Element{
		components.StatTile("star", "Stars", components.Count(o.Stars), ""),
		components.StatTile("fork", "Forks", components.Count(o.Forks), ""),
	}
	if o.HasWatchers {
		tiles = append(tiles, components.StatTile("eye", "Watching", components.Count(o.Watchers), ""))
	}
	tiles = append(tiles, components.StatTile("issue", "Open issues", components.Count(o.OpenIssues), ""))
	if o.HasPulls {
		tiles = append(tiles, components.StatTile("pull-request", "Open PRs", components.Count(o.OpenPulls), ""))
	}
	if d.Downloads.Counted {
		tiles = append(tiles, components.StatTile("download", "Downloads", components.Count(d.Downloads.Total), "all releases"))
	}
	if t := d.Traffic; t != nil && t.HasViews {
		tiles = append(tiles, components.StatTile("globe", "Views", components.Count(t.ViewsTotal), "14 days"))
	}
	if t := d.Traffic; t != nil {
		hint := "14 days"
		if !t.HasViews {
			hint = "30 days"
		}
		tiles = append(tiles, components.StatTile("clone", "Clones", components.Count(t.ClonesTotal), hint))
	}
	return giode.Row(giode.Styles{Width: -1, Gap: 12, Wrap: giode.WrapNoWrap}, tiles...)
}

// pairs lays out the smaller cards two to a row.
func pairs(cards []giode.Element) []giode.Element {
	var rows []giode.Element
	for i := 0; i < len(cards); i += 2 {
		// Each card sits in a growing box: a card that is a component
		// rather than a styled element can't ask to grow itself.
		var row []giode.Element
		for _, c := range cards[i:min(i+2, len(cards))] {
			row = append(row, giode.Box(giode.Styles{FlexGrow: 1, Height: -1}, c))
		}
		if len(row) == 1 {
			row = append(row, giode.Box(giode.Styles{FlexGrow: 1}))
		}
		rows = append(rows, giode.Row(giode.Styles{Width: -1, Gap: 14, Align: giode.AlignStretch, Wrap: giode.WrapNoWrap}, row...))
	}
	return rows
}

// cards are the detail cards the data has something for.
func (v *InsightsView) cards() []giode.Element {
	d := v.data
	var cards []giode.Element
	if v.languages.Visible() {
		cards = append(cards, v.languages)
	}
	if len(d.Contributors) > 0 {
		rows := make([]rankRow, len(d.Contributors))
		for i, c := range d.Contributors {
			rows[i] = rankRow{label: c.Name, value: count(c.Commits, "commit", "commits"), n: c.Commits}
		}
		cards = append(cards, RankingCard("Top contributors", "", rows, ""))
	}
	if d.Downloads.Counted {
		var rows []rankRow
		for i, r := range d.Downloads.Releases {
			if i == 8 {
				break
			}
			rows = append(rows, rankRow{label: r.Name, value: components.Count(r.Total), n: r.Total})
		}
		cards = append(cards, RankingCard("Downloads by release", components.Count(d.Downloads.Total)+" in all", rows, "No release has files yet."))
	}
	if t := d.Traffic; t != nil && t.HasViews {
		rows := make([]rankRow, len(t.Referrers))
		for i, r := range t.Referrers {
			rows[i] = rankRow{label: r.Name, value: components.Count(r.Count) + " views · " + count(r.Uniques, "visitor", "visitors"), n: r.Count}
		}
		cards = append(cards, RankingCard("Referring sites · 14 days", "", rows, "No visits from other sites."))
		rows = make([]rankRow, len(t.Paths))
		for i, p := range t.Paths {
			rows[i] = rankRow{label: p.Path, value: components.Count(p.Count) + " views · " + count(p.Uniques, "visitor", "visitors"), n: p.Count}
		}
		cards = append(cards, RankingCard("Popular content · 14 days", "", rows, "No page views."))
	}
	if d.Community != nil {
		cards = append(cards, CommunityCard(d.Community))
	}
	return cards
}

// content is the scrolling page.
func (v *InsightsView) content() giode.Element {
	kids := []giode.Element{OverviewFacts(v.data.Overview), v.tiles()}
	for _, n := range v.data.Notes {
		kids = append(kids, giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Padding: giode.SymmetricInset(14, 10),
			BorderRadius: theme.Radius, Background: theme.InfoSoft},
			components.Glyph("lock", 14, theme.Info), giode.Text(n, giode.Styles{FontSize: 12.5, Color: theme.Text})))
	}
	if v.data.Traffic != nil {
		kids = append(kids, v.traffic)
	}
	if v.activity.Visible() {
		kids = append(kids, v.activity)
	}
	kids = append(kids, pairs(v.cards())...)
	return giode.Stack(giode.Styles{Width: -1, Gap: 14, Padding: giode.Inset{Right: 12, Bottom: 20}}, kids...)
}

func (v *InsightsView) body() giode.Element {
	switch {
	case !v.linked:
		host := "this repository's host"
		if loc, ok := forge.ParseRemote(v.repo.Origin); ok {
			host = loc.Host
		}
		return components.EmptyState("chart", "Connect "+host,
			"Stars, views, clones and downloads come from the hosting service. Connect an account for "+host+" to see them here.", v.connect)
	case !v.supported:
		return components.EmptyState("chart", "No insights here", v.account.Kind.Title()+" doesn't report repository statistics.", nil)
	case v.loadErr != nil:
		return components.EmptyState("alert", "Couldn't load insights", v.loadErr.Error(), v.retry)
	case !v.loaded:
		return giode.Box(giode.Styles{Width: -1, Padding: giode.UniformInset(40), Justify: giode.JustifyCenter},
			giode.Spinner(giode.Styles{Width: 28, Height: 28, Color: theme.Primary}))
	}
	return v.page
}

// Layout draws the view.
func (v *InsightsView) Layout(gtx giode.Context) giode.Dimensions {
	if v.linked && !v.loading && v.fresh.stale(v.repo, hostedEvery) {
		v.load()
	}
	head := []giode.Element{giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(v.slug, theme.CodeDim))}
	if v.linked && v.supported {
		head = append(head, v.openWeb, v.reload)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Gap: 12},
		giode.Row(giode.Styles{Width: -1, Gap: 10, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.Inset{Left: 4}}, head...),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, v.body()),
	).Layout(gtx)
}
