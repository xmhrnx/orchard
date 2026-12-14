package clone

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
)

// RemoteBrowser lists an account's repositories and clones any number
// of them in one go, marking the ones already on this computer.
type RemoteBrowser struct {
	gen       env.Generation
	env       *env.Env
	jobs      *CloneJobs
	account   *dropdown.Select
	seen      string
	repos     []forge.RemoteRepo
	shown     []forge.RemoteRepo
	loading   bool
	sel       *components.Selection
	search    *components.SearchBox
	list      *giode.LazyListElement
	bulk      *components.BulkBar
	dest      *components.FolderField
	load      *giode.ButtonElement
	connect   *giode.ButtonElement
	loadedFor string
}

func (b *RemoteBrowser) handleAccountChange(int) { b.fetch() }

func (b *RemoteBrowser) handleConnect() { b.env.Nav.Open(env.PageAccounts) }

func (b *RemoteBrowser) listCount() int { return len(b.shown) }

func (b *RemoteBrowser) listKey(i int) any { return b.shown[i].FullName }

func (b *RemoteBrowser) listItem(i int) giode.Element { return b.row(b.shown[i]) }

// NewRemoteBrowser creates the browser. Create it once.
func NewRemoteBrowser(e *env.Env, jobs *CloneJobs) *RemoteBrowser {
	b := &RemoteBrowser{env: e, jobs: jobs, sel: components.NewSelection()}
	b.bindControls(e)
	return b
}

// Layout draws the browser.
func (b *RemoteBrowser) Layout(gtx giode.Context) giode.Dimensions {
	b.syncAccounts()
	b.filter()
	return b.view().Layout(gtx)
}

func (b *RemoteBrowser) row(r forge.RemoteRepo) giode.Element {
	return b.rowView(r, func() giode.Element {

		about := r.Description
		if about == "" {
			about = "No description"
		}
		return b.remoteRowContent(r, about)
	})
}

func (b *RemoteBrowser) body() giode.Element {
	switch {
	case len(b.env.WS.Accounts()) == 0:
		return b.noAccountsYet()
	case b.loading:
		return remoteListBodyBox()
	case len(b.shown) == 0:
		return remoteListNoRepositories()
	}
	return b.bodyView()
}
