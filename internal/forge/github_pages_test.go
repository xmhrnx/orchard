package forge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInsightsPagesWorkflow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/repos/o/r")
		switch path {
		case "":
			w.Write([]byte(`{"has_pages":true}`))
		case "/pages":
			w.Write([]byte(`{"build_type":"workflow","html_url":"https://example.org/","cname":"example.org","https_enforced":true,"source":{"branch":"ignored"}}`))
		case "/deployments":
			if r.URL.Query().Get("environment") != "github-pages" || r.URL.Query().Get("per_page") != "1" {
				t.Errorf("query %s", r.URL.RawQuery)
			}
			w.Write([]byte(`[{"id":83,"sha":"aa0b1234","statuses_url":"https://example.org/ignore-me"}]`))
		case "/deployments/83/statuses":
			w.Write([]byte(`[{"state":"success","updated_at":"2026-12-09T08:12:14Z"}]`))
		case "/stats/commit_activity":
			w.Write([]byte(`[{"week":123,"total":9,"days":[0,1,2,3,1,1,1]}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := &githubClient{http: newHTTP("token"), base: srv.URL}
	in, err := c.Insights(context.Background(), "o/r")
	if err != nil {
		t.Fatal(err)
	}
	p := in.Pages
	if p == nil || !p.Workflow || p.Branch != "" || p.Result != "success" || p.Commit != "aa0b1234" || p.Updated.IsZero() || p.URL != "https://example.org/" || p.Domain != "example.org" || p.HTTPS == nil || !*p.HTTPS {
		t.Fatalf("pages = %+v", p)
	}
	if len(in.Activity) != 1 || len(in.Activity[0].Days) != 7 || in.Activity[0].Days[3] != 3 {
		t.Fatalf("weekday data: %+v", in.Activity)
	}
}

func TestPagesBranchAndLimitedAccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/branch/pages":
			w.Write([]byte(`{"html_url":"https://o.github.io/r/","source":{"branch":"main","path":"/docs"},"https_enforced":false}`))
		case "/branch/pages/builds/latest":
			w.Write([]byte(`{"status":"errored","commit":"abc","error":{"message":"Build failed"}}`))
		case "/limited/deployments":
			w.Write([]byte(`[{"id":1,"sha":"abc"}]`))
		case "/limited/deployments/1/statuses":
			w.Write([]byte(`[{"state":"success","environment_url":"file:///not-a-website"}]`))
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer srv.Close()
	c := &githubClient{http: newHTTP("token"), base: srv.URL}
	p := c.pages(context.Background(), srv.URL+"/branch")
	if p.Workflow || p.Branch != "main" || p.Path != "/docs" || p.Result != "errored" || p.Message != "Build failed" || p.HTTPS == nil || *p.HTTPS {
		t.Fatalf("branch build = %+v", p)
	}
	p = c.pages(context.Background(), srv.URL+"/limited")
	if p.URL != "" || p.HTTPS != nil || p.Result != "success" {
		t.Fatalf("restricted pages = %+v", p)
	}
}
