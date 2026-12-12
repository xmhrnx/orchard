package tag

import (
	"context"

	"orchard/internal/gitx"
	"orchard/ui/env"
)

// act runs a git action in repository id and reloads the tags.
func (v *View) act(id, busy, success string, fn func(ctx context.Context, path string) error) {
	v.env.WS.Do(id, busy, fn, func(err error) {
		v.env.Done(success, err)
		v.load()
	})
}

func (v *View) newTag() {
	label := "Tag name (on the current commit, pushed to origin too)"
	if !v.hasOrigin() {
		label = "Tag name (on the current commit)"
	}
	id := v.repo.ID
	names := make([]string, 0, len(v.tags))
	for _, tag := range v.tags {
		names = append(names, tag.Name)
	}
	v.prompt.Ask("New tag", label, "v1.0.0", gitx.SuggestTag(names), "Create tag", func(name string) {
		pushed := false
		v.env.WS.Do(id, "Tagging", func(ctx context.Context, path string) error {
			var err error
			pushed, err = env.CreateAndPushTag(ctx, path, name, "")
			return err
		}, func(err error) {
			v.env.Done(env.TagCreated(name, pushed), err)
			v.load()
		})
	})
}
