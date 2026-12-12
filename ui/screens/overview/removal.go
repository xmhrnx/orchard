package overview

import (
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/ui/components"
)

func (d *RemoveReposDialog) repos() []*core.RepoState {
	var out []*core.RepoState
	for _, id := range d.ids {
		if r := d.env.WS.Repo(id); r != nil {
			out = append(out, r)
		}
	}
	return out
}

func (d *RemoveReposDialog) removeFromList() {
	ids := d.ids
	d.open = false
	giode.AfterLayout(func() {
		if err := d.env.WS.Remove(ids...); err != nil {
			d.env.Fail("Removing", err)
			return
		}
		d.env.Toasts.Show(giode.ToastSuccess, "Removed "+components.Plural(len(ids), "repository", "repositories")+" from the list")
		d.removed(ids)
	})
}

func (d *RemoveReposDialog) moveToTrash() {
	ids := d.ids
	d.open = false
	d.env.WS.Trash(ids, func(trashed int, err error) {
		if trashed > 0 {
			d.env.Toasts.Show(giode.ToastSuccess, "Moved "+components.Plural(trashed, "repository", "repositories")+" to the trash")
			d.removed(ids)
		}
		d.env.Fail("Deleting", err)
	})
}

// atRisk lists the work in these repositories that deleting would lose.
func atRisk(repos []*core.RepoState) []string {
	var lines []string
	for _, r := range repos {
		st := r.Status
		var what []string
		if n := st.ChangeCount(); n > 0 {
			what = append(what, components.Plural(n, "uncommitted change", "uncommitted changes"))
		}
		if st.Ahead > 0 {
			what = append(what, components.Plural(st.Ahead, "unpushed commit", "unpushed commits"))
		}
		if st.Upstream == "" && !st.Detached && r.Origin != "" {
			what = append(what, "a branch never pushed")
		}
		if r.Origin == "" {
			what = append(what, "no remote copy")
		}
		if st.Stashes > 0 {
			what = append(what, components.Plural(st.Stashes, "stash", "stashes"))
		}
		if len(what) > 0 {
			lines = append(lines, r.Name+": "+strings.Join(what, ", "))
		}
	}
	return lines
}
