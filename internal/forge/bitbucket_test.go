package forge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBitbucketPaginationStaysOnTheAPI(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_ = json.NewEncoder(w).Encode(map[string]any{
			"values": []map[string]any{{"id": hits, "title": "PR"}},
			"next":   "https://evil.example/2.0/repositories/o/r/pullrequests?page=2",
		})
	}))
	defer srv.Close()
	c := &bitbucketClient{http: newHTTP("t"), base: srv.URL + "/2.0"}
	list, err := c.PullRequests(context.Background(), "o/r")
	if err != nil {
		t.Fatal(err)
	}
	if hits != 1 || len(list) != 1 {
		t.Errorf("hits = %d, pulls = %d; want the foreign next link ignored", hits, len(list))
	}
}

func TestBitbucketRejectsTraversingRepo(t *testing.T) {
	c := &bitbucketClient{http: newHTTP("t"), base: "https://api.bitbucket.org/2.0"}
	if err := c.MergePullRequest(context.Background(), "o/../../user", 1); err == nil {
		t.Error("a repository path with .. was accepted")
	}
}
