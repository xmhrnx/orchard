package release

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/env"
)

func (v *View) selected() []forge.Release {
	var out []forge.Release
	for _, r := range v.data.releases {
		if v.sel.Has(r.ID) {
			out = append(out, r)
		}
	}
	return out
}

func (v *View) publish(r forge.Release) {
	slug := v.slug
	env.ForgeBulk(v.env, v.account, []forge.Release{r}, releaseTitle,
		func(ctx context.Context, c forge.Client, r forge.Release) error {
			rs, ok := forge.ReleasesOf(c)
			if !ok {
				return forge.ErrNoReleases
			}
			return rs.PublishRelease(ctx, slug, r.ID)
		}, func(ok int, err error) {
			if ok > 0 {
				v.env.Toasts.Show(giode.ToastSuccess, "Published "+releaseTitle(r))
			}
			v.env.Fail("Publishing", err)
			v.load()
		})
}

func (v *View) confirmDelete(releases []forge.Release, withTags bool) {
	if len(releases) == 0 {
		return
	}
	n := components.Plural(len(releases), "release", "releases")
	body := fmt.Sprintf("%s with notes and assets will be deleted from %s. Tags stay.", n, v.account.Host)
	verb := "Delete"
	if withTags {
		body = fmt.Sprintf("%s will be deleted from %s, and their tags removed from origin and this computer.", n, v.account.Host)
		verb = "Delete all"
	}
	acc, slug, repoID := v.account, v.slug, v.repo.ID
	v.confirm.Ask("Delete "+n+"?", body, verb, true, func() {
		v.sel.Clear()
		v.delete(acc, slug, repoID, releases, withTags)
	})
}

// delete removes releases of the repository slug, whose local copy is
// repoID, from the hosting service.
func (v *View) delete(acc forge.Account, slug, repoID string, releases []forge.Release, withTags bool) {
	env.ForgeBulk(v.env, acc, releases, releaseTitle,
		func(ctx context.Context, c forge.Client, r forge.Release) error {
			rs, ok := forge.ReleasesOf(c)
			if !ok {
				return forge.ErrNoReleases
			}
			return rs.DeleteRelease(ctx, slug, r.ID)
		}, func(ok int, err error) {
			if ok > 0 {
				v.env.Toasts.Show(giode.ToastSuccess, "Deleted "+components.Plural(ok, "release", "releases"))
			}
			v.env.Fail("Some releases weren't deleted", err)
			if withTags && ok > 0 {
				v.deleteTags(repoID, releases)
			}
			v.load()
		})
}

// deleteTags removes the tags of deleted releases with git.
func (v *View) deleteTags(repoID string, releases []forge.Release) {
	tags := make([]string, len(releases))
	for i, r := range releases {
		tags[i] = r.Tag
	}
	v.env.WS.Do(repoID, "Deleting tags", func(ctx context.Context, path string) error {
		return gitx.DeleteTagsIfPresent(ctx, path, tags)
	}, func(err error) { v.env.Done("Removed "+components.Plural(len(tags), "tag", "tags"), err) })
}
