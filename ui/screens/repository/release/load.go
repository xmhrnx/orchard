package release

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/internal/forge"
)

// releasesData is a loaded release list and the service's features.
type releasesData struct {
	releases []forge.Release
	caps     forge.ReleaseCaps
}

// Open loads the releases of a repository.
func (v *View) Open(r *core.RepoState) {
	v.recreate.Reset()
	if v.repo == nil || v.repo.ID != r.ID {
		v.sel.Clear()
		v.data = releasesData{}
		v.opened = ""
		v.confirm.Close()
		v.dialog.Close()
	}
	v.repo = r
	v.account, v.slug, v.linked = v.env.WS.HostedRepo(r)
	v.supported = true
	v.load()
}

// Use the POST response directly. The hosting service's list endpoint can
// lag behind a successful publish. The regular refresh reconciles it later.
func (v *View) created(acc forge.Account, slug string, r forge.Release) {
	if !v.linked || v.account.ID != acc.ID || v.slug != slug {
		return
	}
	if r.ID == "" {
		v.load()
		return
	}
	v.loads.Next()
	v.loading, v.loadErr = false, nil
	v.fresh.Mark(v.repo)
	v.data.releases = forge.WithRelease(v.data.releases, r)
	if !matchesRelease(r, v.query()) {
		v.search.Clear()
	}
	v.list.ScrollToKey(r.ID, giode.LazyAlignStart)
}

func (v *View) load() {
	load := v.loads.Next()
	if !v.linked {
		return
	}
	v.fresh.Mark(v.repo)
	acc, slug, repoID := v.account, v.slug, v.repo.ID
	v.loading = true
	core.Query(v.env.WS, func(ctx context.Context) (releasesData, error) {
		client, err := v.env.WS.Client(acc)
		if err != nil {
			return releasesData{}, err
		}
		rs, ok := forge.ReleasesOf(client)
		if !ok {
			return releasesData{}, forge.ErrNoReleases
		}
		list, err := rs.Releases(ctx, slug)
		return releasesData{releases: list, caps: rs.ReleaseCaps()}, err
	}, func(d releasesData, err error) {
		if !v.loads.Current(load) || v.repo == nil || v.repo.ID != repoID {
			return
		}
		v.loading, v.loadErr = false, nil
		if errors.Is(err, forge.ErrNoReleases) {
			v.supported = false
			return
		}
		if err != nil {
			v.loadErr = err
			return
		}
		v.data = d
		v.sel.Retain(v.allIDs())
		v.refreshPanel()
	})
}

// refreshPanel shows the reloaded version of the open release, or
// closes the panel when it is gone.
func (v *View) refreshPanel() {
	for _, r := range v.data.releases {
		if r.ID == v.opened {
			v.panel.Show(r)
			return
		}
	}
	v.opened = ""
}
