package insights

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
)

// View shows what the hosting service knows about a repository:
// stars, forks and watchers, views and clones, release downloads,
// commit activity, languages, contributors, referrers and community
// standards.
type View struct {
	loads     env.Generation
	fresh     env.Freshness
	env       *env.Env
	repo      *core.RepoState
	account   forge.Account
	slug      string
	linked    bool
	supported bool
	loading   bool
	retryAt   time.Time
	loadErr   error
	data      forge.Insights
	loaded    bool
	page      *scroll.Scroll
	traffic   *TrafficCard
	activity  *ActivityCard
	languages *LanguagesCard
	reload    *components.IconAction
	openWeb   *components.IconAction
	openSite  *giode.ButtonElement
	retry     *giode.ButtonElement
	connect   *giode.ButtonElement
}

func (v *View) handleOpenWeb() {
	if u := v.data.Overview.WebURL; u != "" {
		v.env.OpenURL(u)
	}
}

func (v *View) handleOpenSite() {
	if p := v.data.Pages; p != nil && p.URL != "" {
		v.env.OpenURL(p.URL)
	}
}

func (v *View) handleConnect() { v.env.Nav.Open(env.PageAccounts) }

// New creates the view. Create it once.
func New(e *env.Env) *View {
	v := &View{env: e, traffic: NewTrafficCard(), activity: NewActivityCard(), languages: NewLanguagesCard()}
	v.bindControls()
	return v
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	// Only the visible tab retries pending activity. Active repositories
	// already get a frame on each work-tree check.
	retry := !v.retryAt.IsZero() && !gtx.Now.Before(v.retryAt)
	if v.linked && !v.loading && (retry || v.fresh.Stale(v.repo, env.HostedEvery)) {
		v.retryAt = time.Time{}
		v.load()
	}

	return v.view().Layout(gtx)
}
