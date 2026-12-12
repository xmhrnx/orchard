package forge

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// githubRepoInfo is the part of GitHub's repository object insights use.
type githubRepoInfo struct {
	Description   string    `json:"description"`
	Homepage      string    `json:"homepage"`
	HTMLURL       string    `json:"html_url"`
	DefaultBranch string    `json:"default_branch"`
	Topics        []string  `json:"topics"`
	Stars         int       `json:"stargazers_count"`
	Forks         int       `json:"forks_count"`
	Watchers      int       `json:"subscribers_count"`
	OpenIssues    int       `json:"open_issues_count"`
	Size          int64     `json:"size"`
	HasPages      bool      `json:"has_pages"`
	Private       bool      `json:"private"`
	Archived      bool      `json:"archived"`
	Fork          bool      `json:"fork"`
	CreatedAt     time.Time `json:"created_at"`
	PushedAt      time.Time `json:"pushed_at"`
	License       *struct {
		SPDX string `json:"spdx_id"`
		Name string `json:"name"`
	} `json:"license"`
}

// githubTrafficDay is a day of views or clones.
type githubTrafficDay struct {
	Timestamp time.Time `json:"timestamp"`
	Count     int       `json:"count"`
	Uniques   int       `json:"uniques"`
}

// githubTraffic is the views or clones summary; Days is filled from the
// "views" or "clones" field.
type githubTraffic struct {
	Count   int                `json:"count"`
	Uniques int                `json:"uniques"`
	Views   []githubTrafficDay `json:"views"`
	Clones  []githubTrafficDay `json:"clones"`
}

// githubCommunity is the community profile.
type githubCommunity struct {
	Health int                        `json:"health_percentage"`
	Files  map[string]json.RawMessage `json:"files"`
}

// githubCommunityFiles names the community files in the order shown.
var githubCommunityFiles = []struct{ key, name string }{
	{"readme", "README"},
	{"license", "License"},
	{"contributing", "Contributing guide"},
	{"code_of_conduct", "Code of conduct"},
	{"issue_template", "Issue templates"},
	{"pull_request_template", "Pull request template"},
}

// Insights gathers GitHub's statistics for a repository, asking for the
// parts at the same time. Traffic needs push access; without it the
// rest still comes back, with a note.
func (c *githubClient) Insights(ctx context.Context, repo string) (Insights, error) {
	var (
		in      Insights
		info    githubRepoInfo
		infoErr error
		mu      sync.Mutex
		wg      sync.WaitGroup
	)
	base, err := c.repoURL(repo)
	if err != nil {
		return Insights{}, err
	}
	note := func(s string) {
		mu.Lock()
		in.Notes = append(in.Notes, s)
		mu.Unlock()
	}
	wg.Go(func() {
		_, infoErr = c.http.get(ctx, base, &info)
		if infoErr == nil && info.HasPages {
			in.Pages = c.pages(ctx, base)
		}
	})
	wg.Go(func() { in.Overview.OpenPulls, in.Overview.HasPulls = c.openPulls(ctx, repo) })
	wg.Go(func() {
		var langs map[string]float64
		if _, err := c.http.get(ctx, base+"/languages", &langs); err == nil {
			in.Languages = sharesOf(langs)
		}
	})
	wg.Go(func() { in.Contributors = c.contributors(ctx, base) })
	wg.Go(func() { in.Activity, in.ActivityPending = c.activity(ctx, base) })
	wg.Go(func() {
		t, err := c.traffic(ctx, base)
		switch {
		case errors.Is(err, errNoTrafficAccess):
			note(trafficNote)
			return
		case err != nil:
			note("Traffic couldn't be loaded: " + err.Error())
			return
		}
		in.Traffic = t
	})
	wg.Go(func() { in.Community = c.community(ctx, base) })
	wg.Go(func() {
		releases, err := c.Releases(ctx, repo)
		if err == nil {
			in.Downloads = downloadsOf(releases, true)
		}
	})
	wg.Wait()
	if infoErr != nil {
		return Insights{}, infoErr
	}
	in.Overview = info.overview(in.Overview)
	return in, nil
}

// overview fills the headline numbers. GitHub counts pull requests as
// issues, so they're taken off the issue count when known.
func (r githubRepoInfo) overview(o Overview) Overview {
	o.Description, o.Homepage, o.WebURL, o.DefaultBranch = r.Description, r.Homepage, r.HTMLURL, r.DefaultBranch
	o.Topics, o.Stars, o.Forks, o.Watchers, o.HasWatchers = r.Topics, r.Stars, r.Forks, r.Watchers, true
	o.OpenIssues = r.OpenIssues
	if o.HasPulls {
		o.OpenIssues = max(0, r.OpenIssues-o.OpenPulls)
	}
	o.SizeKB, o.Private, o.Archived, o.Fork, o.Created, o.Pushed = r.Size, r.Private, r.Archived, r.Fork, r.CreatedAt, r.PushedAt
	if r.License != nil && r.License.SPDX != "NOASSERTION" {
		o.License = r.License.SPDX
	}
	return o
}

// openPulls counts open pull requests with the search API.
func (c *githubClient) openPulls(ctx context.Context, repo string) (int, bool) {
	var res struct {
		Total int `json:"total_count"`
	}
	q := url.QueryEscape("repo:" + repo + " is:pr is:open")
	if _, err := c.http.get(ctx, c.base+"/search/issues?per_page=1&q="+q, &res); err != nil {
		return 0, false
	}
	return res.Total, true
}

func (c *githubClient) contributors(ctx context.Context, base string) []Contributor {
	var list []struct {
		Login         string `json:"login"`
		Contributions int    `json:"contributions"`
		HTMLURL       string `json:"html_url"`
	}
	if _, err := c.http.get(ctx, base+"/contributors?per_page=12", &list); err != nil {
		return nil
	}
	out := make([]Contributor, len(list))
	for i, p := range list {
		out[i] = Contributor{Name: p.Login, Commits: p.Contributions, WebURL: p.HTMLURL}
	}
	return out
}

// activity reads the weekly commit counts of the last year. GitHub
// answers 202 while it computes them.
func (c *githubClient) activity(ctx context.Context, base string) ([]WeekCount, bool) {
	var raw json.RawMessage
	resp, err := c.http.get(ctx, base+"/stats/commit_activity", &raw)
	if err != nil {
		return nil, false
	}
	if resp.StatusCode == http.StatusAccepted {
		return nil, true
	}
	var weeks []struct {
		Week  int64 `json:"week"`
		Total int   `json:"total"`
		Days  []int `json:"days"`
	}
	if json.Unmarshal(raw, &weeks) != nil {
		return nil, false
	}
	out := make([]WeekCount, len(weeks))
	for i, w := range weeks {
		out[i] = WeekCount{Week: time.Unix(w.Week, 0).UTC(), Count: w.Total, Days: w.Days}
	}
	return out, false
}

// errNoTrafficAccess is returned when the account can't see traffic.
var errNoTrafficAccess = errors.New("traffic needs push access")

// trafficNote explains missing traffic in the app.
const trafficNote = "Views, clones and referrers are only shown to people who can push to the repository."

func (c *githubClient) traffic(ctx context.Context, base string) (*Traffic, error) {
	var views, clones githubTraffic
	resp, err := c.http.get(ctx, base+"/traffic/views", &views)
	if err != nil {
		if resp != nil && (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound) {
			return nil, errNoTrafficAccess
		}
		return nil, err
	}
	t := &Traffic{HasViews: true, HasUniques: true, ViewsTotal: views.Count, ViewsUnique: views.Uniques, Views: days(views.Views)}
	if _, err := c.http.get(ctx, base+"/traffic/clones", &clones); err == nil {
		t.ClonesTotal, t.ClonesUnique, t.Clones = clones.Count, clones.Uniques, days(clones.Clones)
	}
	var refs []struct {
		Referrer string `json:"referrer"`
		Count    int    `json:"count"`
		Uniques  int    `json:"uniques"`
	}
	if _, err := c.http.get(ctx, base+"/traffic/popular/referrers", &refs); err == nil {
		for _, r := range refs {
			t.Referrers = append(t.Referrers, Referrer{Name: r.Referrer, Count: r.Count, Uniques: r.Uniques})
		}
	}
	var paths []struct {
		Path    string `json:"path"`
		Title   string `json:"title"`
		Count   int    `json:"count"`
		Uniques int    `json:"uniques"`
	}
	if _, err := c.http.get(ctx, base+"/traffic/popular/paths", &paths); err == nil {
		for _, p := range paths {
			t.Paths = append(t.Paths, PopularPath{Path: p.Path, Title: p.Title, Count: p.Count, Uniques: p.Uniques})
		}
	}
	return t, nil
}

func days(list []githubTrafficDay) []DayCount {
	out := make([]DayCount, len(list))
	for i, d := range list {
		out[i] = DayCount{Day: d.Timestamp, Count: d.Count, Uniques: d.Uniques}
	}
	return out
}

func (c *githubClient) community(ctx context.Context, base string) *Community {
	var p githubCommunity
	if _, err := c.http.get(ctx, base+"/community/profile", &p); err != nil {
		return nil
	}
	out := &Community{Health: p.Health}
	for _, f := range githubCommunityFiles {
		raw, ok := p.Files[f.key]
		out.Files = append(out.Files, CommunityFile{Name: f.name, Present: ok && string(raw) != "null"})
	}
	return out
}
