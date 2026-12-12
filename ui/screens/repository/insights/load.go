package insights

import (
	"context"
	"errors"
	"time"

	"orchard/internal/core"
	"orchard/internal/forge"
)

// insightsRetry is how soon to ask again while the service is still
// computing statistics.
const insightsRetry = 6 * time.Second

// errNoInsights marks services without an insights API.
var errNoInsights = errors.New("no insights")

// Open loads the insights of a repository.
func (v *View) Open(r *core.RepoState) {
	if v.repo == nil || v.repo.ID != r.ID {
		v.show(forge.Insights{})
		v.loaded = false
	}
	v.repo = r
	v.account, v.slug, v.linked = v.env.WS.HostedRepo(r)
	v.supported = true
	v.load()
}

func (v *View) load() {
	load := v.loads.Next()
	v.retryAt = time.Time{}
	v.loading, v.loadErr = false, nil
	if !v.linked {
		return
	}
	v.fresh.Mark(v.repo)
	acc, slug, repoID := v.account, v.slug, v.repo.ID
	v.loading = true
	core.Query(v.env.WS, func(ctx context.Context) (forge.Insights, error) {
		client, err := v.env.WS.Client(acc)
		if err != nil {
			return forge.Insights{}, err
		}
		src, ok := forge.InsightsOf(client)
		if !ok {
			return forge.Insights{}, errNoInsights
		}
		return src.Insights(ctx, slug)
	}, func(d forge.Insights, err error) {
		if !v.loads.Current(load) || v.repo == nil || v.repo.ID != repoID {
			return
		}
		v.loading, v.loadErr = false, nil
		switch {
		case errors.Is(err, errNoInsights):
			v.supported = false
		case err != nil:
			v.loadErr = err
		default:
			v.show(d)
			v.loaded = true
			v.retryAt = time.Time{}
			if d.ActivityPending {
				v.retryAt = time.Now().Add(insightsRetry)
			}
		}
	})
}

func (v *View) show(d forge.Insights) {
	v.data = d
	v.traffic.Set(d.Traffic)
	v.activity.Set(d.Activity, d.ActivityPending)
	v.languages.Set(d.Languages)
}
