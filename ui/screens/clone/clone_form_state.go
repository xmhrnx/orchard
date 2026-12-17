package clone

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// CloneForm clones any repository by URL, from any host.
type CloneForm struct {
	env       *env.Env
	jobs      *CloneJobs
	url       *input.Input
	dest      *components.FolderField
	folder    *input.Input
	branch    *input.Input
	group     *input.Input
	shallow   *checkbox.Checkbox
	recursive *checkbox.Checkbox
	clone     *giode.ButtonElement
}

func (f *CloneForm) handleURLSubmit(string) { f.start() }

// NewCloneForm creates the form. Create it once.
func NewCloneForm(e *env.Env, jobs *CloneJobs) *CloneForm {
	f := &CloneForm{env: e, jobs: jobs}
	f.bindUrlControls(e)
	box := giode.Styles{Background: theme.Primary, BorderColor: theme.CheckOutline, Color: theme.Text}
	f.bindShallowControls(box)
	f.recursive.SetChecked(true)
	f.clone = f.newClone()
	return f
}

// Prefill sets the destination to the default clone folder.
func (f *CloneForm) Prefill() {
	if f.dest.Path() == "" {
		f.dest.SetPath(f.env.WS.Settings().CloneDir)
	}
}

func (f *CloneForm) start() {
	url := strings.TrimSpace(f.url.Text())
	if url == "" {
		f.env.Toasts.Show(giode.ToastWarning, "Paste the repository's URL first")
		f.url.Focus()
		return
	}
	req := core.CloneRequest{
		URL: url, ParentDir: f.dest.Path(), Folder: strings.TrimSpace(f.folder.Text()),
		Branch: strings.TrimSpace(f.branch.Text()), Shallow: f.shallow.Checked(),
		Recursive: f.recursive.Checked(), Group: strings.TrimSpace(f.group.Text()),
	}
	if loc, ok := forge.ParseRemote(url); ok && strings.HasPrefix(url, "http") {
		if acc, ok := forge.MatchAccount(f.env.WS.Accounts(), loc); ok {
			req.Account = &acc
		}
	}
	f.jobs.Start(req)
	f.url.SetText("")
	f.folder.SetText("")
}

// Layout draws the form.
func (f *CloneForm) Layout(gtx giode.Context) giode.Dimensions {
	target := "Will clone into " + components.ShortPath(f.dest.Path())
	if u := strings.TrimSpace(f.url.Text()); u != "" {
		req := core.CloneRequest{URL: u, ParentDir: f.dest.Path(), Folder: strings.TrimSpace(f.folder.Text())}
		target = "Will clone " + gitx.RepoNameFromURL(u) + " into " + components.ShortPath(req.Dest())
	}
	return f.view(target).Layout(gtx)
}
