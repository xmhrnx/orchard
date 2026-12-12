package tag

import (
	"context"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
	"orchard/ui/components"
)

func (v *View) confirmDelete(everywhere bool) {
	var names, local []string
	for _, t := range v.tags {
		if v.sel.Has(t.Name) {
			names = append(names, t.Name)
			if t.Local {
				local = append(local, t.Name)
			}
		}
	}
	if !everywhere {
		if len(local) == 0 {
			v.env.Toasts.Show(giode.ToastInfo, "None of these tags exist on this computer")
			return
		}
		n, id := components.Plural(len(local), "tag", "tags"), v.repo.ID
		v.confirm.Ask("Delete "+n+"?", n+" will be deleted from this computer. Origin keeps its copies.", "Delete", true, func() {
			v.sel.Clear()
			v.act(id, "Deleting tags", "Deleted "+n, func(ctx context.Context, path string) error {
				return gitx.DeleteTags(ctx, path, local, "")
			})
		})
		return
	}
	if v.hasOrigin() && !v.compared() {
		v.env.Toasts.Show(giode.ToastWarning, "Orchard couldn't check origin's tags yet, so it won't delete there. Reload and try again.")
		return
	}
	plan, id := gitx.PlanTagDeletions(v.local, v.remote, names, gitx.KeepOrigin), v.repo.ID
	v.confirm.Ask("Delete "+components.Plural(len(plan), "tag", "tags")+"?", deletionSummary(plan, v.differing(names)), "Delete", true, func() {
		v.sel.Clear()
		v.act(id, "Deleting tags", "Deleted "+components.Plural(len(plan), "tag", "tags"), func(ctx context.Context, path string) error {
			return gitx.DeleteTagsSafely(ctx, path, "origin", plan)
		})
	})
}

// differing counts the named tags that differ between here and origin.
func (v *View) differing(names []string) int {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	n := 0
	for _, t := range v.tags {
		if want[t.Name] && t.Differs {
			n++
		}
	}
	return n
}

// deletionSummary says exactly what a deletion will remove where.
func deletionSummary(plan []gitx.TagDeletion, differing int) string {
	var both, here, there int
	for _, d := range plan {
		switch {
		case d.Local && d.RemoteObject != "":
			both++
		case d.Local:
			here++
		default:
			there++
		}
	}
	var parts []string
	if both > 0 {
		parts = append(parts, components.Plural(both, "tag", "tags")+" from this computer and from origin")
	}
	if here > 0 {
		parts = append(parts, components.Plural(here, "tag", "tags")+" from this computer only")
	}
	if there > 0 {
		parts = append(parts, components.Plural(there, "tag", "tags")+" from origin only")
	}
	body := "Deletes " + strings.Join(parts, ", ") + "."
	if differing > 0 {
		body += " " + components.Plural(differing, "tag points", "tags point") + " at a different commit on origin: origin's copy is kept."
	}
	return body
}
