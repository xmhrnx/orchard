package screens

import (
	"testing"
	"time"

	"orchard/internal/forge"
	"orchard/ui/env"
)

func TestCreatedReleaseIsVisibleWithoutReload(t *testing.T) {
	v := NewReleasesView(&env.Env{})
	v.account, v.slug, v.linked = forge.Account{ID: "account"}, "org/project", true
	v.data.releases = []forge.Release{{ID: "draft", Draft: true}, {ID: "old", Latest: true}}
	older := v.loads.next()
	v.loading = true
	r := forge.Release{ID: "new", Tag: "v2", Published: time.Now()}
	v.created(v.account, "other/repo", r)
	if !v.loads.current(older) || len(v.data.releases) != 2 {
		t.Fatal("another repository changed the active list")
	}
	v.created(v.account, v.slug, r)
	v.created(v.account, v.slug, r)
	v.filter()
	if v.loads.current(older) || v.loading || len(v.shown) != 3 || v.shown[1].ID != "new" || !v.shown[1].Latest || v.shown[2].Latest {
		t.Fatalf("after creation: %+v", v.shown)
	}
}
