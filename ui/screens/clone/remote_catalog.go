package clone

import (
	"context"
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/internal/forge"
)

// Prefill readies the browser when the page opens.
func (b *RemoteBrowser) Prefill() {
	if b.dest.Path() == "" {
		b.dest.SetPath(b.env.WS.Settings().CloneDir)
	}
	b.syncAccounts()
	if acc, ok := b.current(); ok && b.loadedFor != acc.ID {
		b.fetch()
	}
}

func (b *RemoteBrowser) syncAccounts() {
	var labels []string
	for _, a := range b.env.WS.Accounts() {
		labels = append(labels, a.Username+" @ "+a.Host)
	}
	key := strings.Join(labels, "\x00")
	if key == b.seen {
		return
	}
	b.seen = key
	if len(labels) == 0 {
		labels = []string{"No accounts"}
	}
	b.account.SetOptions(labels...)
}

func (b *RemoteBrowser) current() (forge.Account, bool) {
	accs := b.env.WS.Accounts()
	i := b.account.Selected()
	if i < 0 || i >= len(accs) {
		return forge.Account{}, false
	}
	return accs[i], true
}

func (b *RemoteBrowser) fetch() {
	tag := b.gen.Next()
	acc, ok := b.current()
	if !ok {
		b.loading = false
		return
	}
	if acc.ID != b.loadedFor {
		// Another account's list and picks must not be cloned as this one's.
		b.repos = nil
		b.sel.Clear()
	}
	b.loading, b.loadedFor = true, acc.ID
	core.Query(b.env.WS, func(ctx context.Context) ([]forge.RemoteRepo, error) {
		client, err := b.env.WS.Client(acc)
		if err != nil {
			return nil, err
		}
		return client.Repositories(ctx)
	}, func(repos []forge.RemoteRepo, err error) {
		if !b.gen.Current(tag) {
			return // another account was picked meanwhile
		}
		b.loading = false
		b.env.Fail("Listing repositories", err)
		b.repos = repos
		b.sel.Clear()
	})
}

// cloned reports whether a remote repository is already tracked.
func (b *RemoteBrowser) cloned(r forge.RemoteRepo) bool {
	for _, t := range b.env.WS.Repos() {
		if loc, ok := forge.ParseRemote(t.Origin); ok && strings.EqualFold(loc.Repo, r.FullName) {
			return true
		}
	}
	return false
}

func (b *RemoteBrowser) cloneSelected() {
	acc, ok := b.current()
	if !ok {
		b.env.Toasts.Show(giode.ToastWarning, "Pick an account first")
		return
	}
	ssh := b.env.WS.Settings().PreferSSH
	n := 0
	for _, r := range b.repos {
		if !b.sel.Has(r.FullName) {
			continue
		}
		url := r.CloneHTTPS
		if ssh && r.CloneSSH != "" {
			url = r.CloneSSH
		}
		req := core.CloneRequest{URL: url, ParentDir: b.dest.Path(), Recursive: true}
		if !ssh {
			req.Account = &acc
		}
		b.jobs.Start(req)
		n++
	}
	b.sel.Clear()
	b.env.Toasts.Show(giode.ToastInfo, fmt.Sprintf("Cloning %d repositories…", n))
}

func (b *RemoteBrowser) filter() {
	q := strings.ToLower(b.search.Query())
	b.shown = b.shown[:0]
	for _, r := range b.repos {
		if q == "" || strings.Contains(strings.ToLower(r.FullName+" "+r.Description), q) {
			b.shown = append(b.shown, r)
		}
	}
}
