package release

import (
	"testing"
	"time"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/ui/env"
)

func TestCreatedReleaseIsVisibleWithoutReload(t *testing.T) {
	v := New(&env.Env{})
	v.account, v.slug, v.linked = forge.Account{ID: "account"}, "org/project", true
	v.data.releases = []forge.Release{{ID: "draft", Draft: true}, {ID: "old", Latest: true}}
	older := v.loads.Next()
	v.loading = true
	r := forge.Release{ID: "new", Tag: "v2", Published: time.Now()}
	v.created(v.account, "other/repo", r)
	if !v.loads.Current(older) || len(v.data.releases) != 2 {
		t.Fatal("another repository changed the active list")
	}
	v.created(v.account, v.slug, r)
	v.created(v.account, v.slug, r)
	v.filter()
	if v.loads.Current(older) || v.loading || len(v.shown) != 3 || v.shown[1].ID != "new" || !v.shown[1].Latest || v.shown[2].Latest {
		t.Fatalf("after creation: %+v", v.shown)
	}
}

func TestRecreatedReleaseReplacesOldRow(t *testing.T) {
	v := New(&env.Env{})
	v.account, v.slug, v.linked = forge.Account{ID: "work"}, "org/app", true
	old := forge.Release{ID: "123", Tag: "v1"}
	v.opened = old.ID
	v.data.releases = []forge.Release{old}
	v.sel.Set(old.ID, true)
	result := forge.Release{ID: "456", Tag: "v1"}
	v.recreated(core.Recreation{Account: v.account, Slug: v.slug, Release: old}, result)
	if len(v.data.releases) != 1 || v.data.releases[0].ID != "456" || v.opened != "456" || v.panel.ID() != "456" || v.sel.Has(old.ID) {
		t.Fatal("stale release after recreation")
	}
}
