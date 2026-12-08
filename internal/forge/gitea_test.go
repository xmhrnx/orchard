package forge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestGiteaReleasesPageUntilEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() != "/repos/o/my%20r/releases" {
			t.Errorf("path = %q", r.URL.EscapedPath())
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		var list []map[string]any
		if page <= 2 { // a server capping pages at 2 items, below the limit asked
			list = []map[string]any{{"id": page*10 + 1, "tag_name": "a"}, {"id": page*10 + 2, "tag_name": "b"}}
		}
		_ = json.NewEncoder(w).Encode(list)
	}))
	defer srv.Close()
	c := &giteaClient{http: newHTTP("t"), base: srv.URL}
	list, err := c.Releases(context.Background(), "o/my r")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 4 {
		t.Errorf("releases = %d, want 4 from two short pages", len(list))
	}
}

func TestGiteaReleasesErrorReturnsNothing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "1" {
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 1, "tag_name": "v1"}})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := &giteaClient{http: newHTTP("t"), base: srv.URL}
	list, err := c.Releases(context.Background(), "o/r")
	if err == nil || list != nil {
		t.Errorf("releases = %v, %v; want nil and an error", list, err)
	}
}
