package forge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGithubInsightsWithoutPushAccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/repos/o/r")
		reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		switch {
		case r.URL.Path == "/search/issues":
			if got := r.URL.Query().Get("q"); got != "repo:o/r is:pr is:open" {
				t.Errorf("search q = %q", got)
			}
			reply(map[string]any{"total_count": 3})
		case path == "":
			reply(map[string]any{
				"stargazers_count": 42, "forks_count": 7, "subscribers_count": 5, "open_issues_count": 10,
				"license": map[string]any{"spdx_id": "MIT"}, "topics": []string{"git"},
			})
		case path == "/languages":
			reply(map[string]int{"Go": 300, "Shell": 100})
		case path == "/contributors":
			reply([]map[string]any{{"login": "dev", "contributions": 12}})
		case path == "/stats/commit_activity":
			w.WriteHeader(http.StatusAccepted) // still computing
			reply(map[string]any{})
		case strings.HasPrefix(path, "/traffic/"):
			w.WriteHeader(http.StatusForbidden)
			reply(map[string]any{"message": "Must have push access to repository"})
		case path == "/community/profile":
			reply(map[string]any{"health_percentage": 71, "files": map[string]any{"readme": map[string]any{"url": "x"}, "license": nil}})
		case path == "/releases":
			reply([]map[string]any{
				{"id": 1, "tag_name": "v1", "assets": []map[string]any{{"name": "a", "download_count": 5}, {"name": "b", "download_count": 6}}},
				{"id": 2, "tag_name": "v2", "name": "Two", "assets": []map[string]any{{"name": "c", "download_count": 20}}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := &githubClient{http: newHTTP("tok"), base: srv.URL}
	in, err := c.Insights(context.Background(), "o/r")
	if err != nil {
		t.Fatal(err)
	}
	o := in.Overview
	if o.Stars != 42 || o.Forks != 7 || o.Watchers != 5 || o.License != "MIT" {
		t.Errorf("overview = %+v", o)
	}
	if o.OpenPulls != 3 || o.OpenIssues != 7 {
		t.Errorf("issues %d, pulls %d; want pull requests taken off the issue count: 7 and 3", o.OpenIssues, o.OpenPulls)
	}
	if len(in.Languages) != 2 || in.Languages[0].Name != "Go" || in.Languages[0].Share != 0.75 {
		t.Errorf("languages = %+v", in.Languages)
	}
	if !in.ActivityPending {
		t.Error("a 202 from commit_activity should read as pending")
	}
	if in.Traffic != nil || len(in.Notes) != 1 || in.Notes[0] != trafficNote {
		t.Errorf("traffic %+v, notes %q; want no traffic and the push-access note", in.Traffic, in.Notes)
	}
	if in.Community == nil || in.Community.Health != 71 || !in.Community.Files[0].Present || in.Community.Files[1].Present {
		t.Errorf("community = %+v", in.Community)
	}
	d := in.Downloads
	if !d.Counted || d.Total != 31 || d.Releases[0].Name != "Two" || d.Releases[0].Total != 20 || d.Releases[1].Total != 11 {
		t.Errorf("downloads = %+v", d)
	}
}

func TestGithubTraffic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply := func(s string) { _, _ = w.Write([]byte(s)) }
		switch r.URL.Path {
		case "/traffic/views":
			reply(`{"count":9,"uniques":4,"views":[{"timestamp":"2026-12-01T00:00:00Z","count":9,"uniques":4}]}`)
		case "/traffic/clones":
			reply(`{"count":3,"uniques":2,"clones":[{"timestamp":"2026-12-01T00:00:00Z","count":3,"uniques":2}]}`)
		case "/traffic/popular/referrers":
			reply(`[{"referrer":"news.ycombinator.com","count":5,"uniques":3}]`)
		case "/traffic/popular/paths":
			reply(`[{"path":"/o/r","title":"o/r","count":8,"uniques":4}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := &githubClient{http: newHTTP(""), base: srv.URL}
	tr, err := c.traffic(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if tr.ViewsTotal != 9 || tr.ViewsUnique != 4 || len(tr.Views) != 1 || tr.ClonesTotal != 3 || tr.Clones[0].Uniques != 2 {
		t.Errorf("traffic = %+v", tr)
	}
	if len(tr.Referrers) != 1 || tr.Referrers[0].Name != "news.ycombinator.com" || len(tr.Paths) != 1 {
		t.Errorf("referrers %+v, paths %+v", tr.Referrers, tr.Paths)
	}
}

func TestGitlabFetchesComeOldestFirst(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"fetches":{"total":7,"days":[{"count":4,"date":"2026-12-02"},{"count":3,"date":"2026-12-01"}]}}`))
	}))
	defer srv.Close()
	c := &gitlabClient{http: newHTTP(""), base: srv.URL}
	tr, err := c.fetches(context.Background(), srv.URL+"/projects/x")
	if err != nil {
		t.Fatal(err)
	}
	if tr.ClonesTotal != 7 || len(tr.Clones) != 2 || tr.Clones[0].Day.Day() != 1 || tr.HasViews {
		t.Errorf("fetches = %+v", tr)
	}
}

func TestSharesOfIgnoresEmpty(t *testing.T) {
	if got := sharesOf(map[string]float64{}); got != nil {
		t.Errorf("got %v", got)
	}
}
