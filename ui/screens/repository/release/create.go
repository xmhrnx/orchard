package release

import (
	"context"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/internal/gitx"
	"orchard/ui/components"
)

// Open shows an empty form for a hosted repository; target is the
// branch new tags are made from.
func (d *CreateDialog) Open(acc forge.Account, slug, target, path string, hasOrigin bool, caps forge.ReleaseCaps, names []string) {
	d.account, d.slug, d.caps, d.open = acc, slug, caps, true
	for _, f := range []*input.Input{d.tag, d.name, d.notes} {
		f.SetText("")
	}
	d.target.SetText(target)
	for _, c := range []*checkbox.Checkbox{d.draft, d.prerelease, d.generate} {
		c.SetChecked(false)
	}
	d.create.Loading(false)
	d.tag.Focus()
	d.request++
	request := d.request
	d.suggest(names)
	core.Query(d.env.WS, func(ctx context.Context) ([]string, error) {
		local, _ := gitx.Tags(ctx, path)
		for _, tag := range local {
			names = append(names, tag.Name)
		}
		if hasOrigin {
			remote, _ := gitx.RemoteTags(ctx, path, "origin")
			for _, tag := range remote {
				names = append(names, tag.Name)
			}
		}
		return names, nil
	}, func(tags []string, _ error) {
		if d.open && d.request == request {
			d.suggest(tags)
		}
	})
}

// Close dismisses the dialog and detaches any pending callbacks from its fields.
func (d *CreateDialog) Close() {
	d.open = false
	d.request++
}

func (d *CreateDialog) suggest(names []string) {
	d.suggestions = nil
	for _, tag := range gitx.SuggestTags(names) {
		d.suggestions = append(d.suggestions, components.Button("Use "+tag, "", components.Secondary, func() {
			d.tag.SetText(tag)
			d.tag.Focus()
		}))
	}
}

func (d *CreateDialog) submit() {
	rel := forge.NewRelease{
		Tag: strings.TrimSpace(d.tag.Text()), Target: strings.TrimSpace(d.target.Text()),
		Name: strings.TrimSpace(d.name.Text()), Notes: d.notes.Text(),
		Draft: d.draft.Checked(), Prerelease: d.prerelease.Checked(), GenerateNotes: d.generate.Checked(),
	}
	if rel.Tag == "" {
		d.env.Toasts.Show(giode.ToastWarning, "Give the release a tag")
		d.tag.Focus()
		return
	}
	if rel.Name == "" {
		rel.Name = rel.Tag
	}
	acc, slug, request := d.account, d.slug, d.request
	d.create.Loading(true)
	core.Query(d.env.WS, func(ctx context.Context) (forge.Release, error) {
		client, err := d.env.WS.Client(acc)
		if err != nil {
			return forge.Release{}, err
		}
		rs, ok := forge.ReleasesOf(client)
		if !ok {
			return forge.Release{}, forge.ErrNoReleases
		}
		return rs.CreateRelease(ctx, slug, rel)
	}, func(created forge.Release, err error) {
		if d.request == request {
			d.create.Loading(false)
			if err == nil {
				d.open = false
			}
		}
		if err != nil {
			d.env.Fail("Creating the release", err)
			return
		}
		what := "Published "
		if rel.Draft {
			what = "Drafted "
		}
		d.env.Toasts.Show(giode.ToastSuccess, what+rel.Name)
		d.onCreated(acc, slug, created)
	})
}
