package forge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSortReleasesMarksTheNewestStableAsLatest(t *testing.T) {
	now := time.Now()
	list := sortReleases([]Release{
		{Tag: "v1", Published: now.Add(-48 * time.Hour)},
		{Tag: "v3-rc", Prerelease: true, Published: now},
		{Tag: "v2", Published: now.Add(-time.Hour)},
		{Tag: "v4", Draft: true},
	})
	order := ""
	var orderSb21 strings.Builder
	for _, r := range list {
		orderSb21.WriteString(r.Tag + " ")
	}
	order += orderSb21.String()
	if order != "v4 v3-rc v2 v1 " {
		t.Errorf("order = %q, want drafts first then newest", order)
	}
	for _, r := range list {
		if r.Latest != (r.Tag == "v2") {
			t.Errorf("%s latest = %v", r.Tag, r.Latest)
		}
	}
}

func TestGithubReleases(t *testing.T) {
	var created map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode([]map[string]any{{
				"id": 5, "tag_name": "v1.0.0", "name": "First", "body": "notes",
				"published_at": time.Now().Format(time.RFC3339), "author": map[string]string{"login": "dev"},
				"assets": []map[string]any{{"name": "app.zip", "size": 2048, "download_count": 9}},
			}})
		case http.MethodPost:
			json.NewDecoder(r.Body).Decode(&created)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{"id": 6, "tag_name": "v2", "draft": true, "body": "generated"})
		}
	}))
	defer srv.Close()
	c := &githubClient{http: newHTTP("t"), base: srv.URL}
	list, err := c.Releases(context.Background(), "o/r")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || !list[0].Latest || list[0].Assets[0].Downloads != 9 {
		t.Fatalf("releases = %+v", list)
	}
	draft, err := c.CreateRelease(context.Background(), "o/r", NewRelease{Tag: "v2", Target: "main", Draft: true, GenerateNotes: true})
	if err != nil {
		t.Fatal(err)
	}
	if draft.ID != "6" || !draft.Draft || draft.Notes != "generated" {
		t.Fatalf("created release = %+v", draft)
	}
	if created["tag_name"] != "v2" || created["target_commitish"] != "main" || created["draft"] != true || created["generate_release_notes"] != true {
		t.Errorf("create body = %v", created)
	}
}

func TestEveryClientExceptBitbucketHasReleases(t *testing.T) {
	for _, k := range Kinds {
		c, err := New(Account{Kind: k, Host: DefaultHost(k)}, "t")
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := ReleasesOf(c); ok == (k == Bitbucket) {
			t.Errorf("%s: releases supported = %v", k, ok)
		}
	}
}

func TestCreatedReleaseResponses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/o/r/releases":
			w.Write([]byte(`{"id":27,"tag_name":"v3","body":"notes"}`))
		case "/projects/o/r/releases":
			w.Write([]byte(`{"tag_name":"v3","description":"notes"}`))
		case "/repos/o/empty/releases":
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	defer srv.Close()
	gitea := &giteaClient{http: newHTTP("token"), base: srv.URL}
	gitlab := &gitlabClient{http: newHTTP("token"), base: srv.URL}
	for id, client := range map[string]Releases{"27": gitea, "v3": gitlab} {
		r, err := client.CreateRelease(context.Background(), "o/r", NewRelease{Tag: "v3"})
		if err != nil || r.ID != id || r.Tag != "v3" || r.Notes != "notes" {
			t.Errorf("created %+v, err %v", r, err)
		}
	}
	if r, err := gitea.CreateRelease(context.Background(), "o/empty", NewRelease{Tag: "v3"}); err != nil || r.ID != "" {
		t.Errorf("empty response = %+v, %v", r, err)
	}
	if _, err := gitea.CreateRelease(context.Background(), "o/denied", NewRelease{Tag: "v3"}); err == nil {
		t.Error("creation failure was ignored")
	}
}

func TestFileDownloadsFromMultiplePages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("page") {
		case "1":
			w.Header().Set("Link", `<https://example.org/ignore-me>; rel="next"`)
			w.Write([]byte(`[{"id":5,"assets":[{"name":"app.zip","download_count":2},{"name":"app.dmg","download_count":6}]}]`))
		case "2":
			w.Write([]byte(`[{"id":4,"assets":[{"name":"app.zip","download_count":7}]}]`))
		default:
			t.Errorf("unexpected page %s", r.URL)
		}
	}))
	defer srv.Close()
	c := &githubClient{http: newHTTP("token"), base: srv.URL}
	list, err := c.Releases(context.Background(), "o/r")
	if err != nil {
		t.Fatal(err)
	}
	d := downloadsOf(list, true)
	if d.Total != 15 || len(d.Files) != 2 || d.Files[0].Name != "app.zip" || d.Files[0].Total != 9 {
		t.Fatalf("downloads = %+v", d)
	}
}
