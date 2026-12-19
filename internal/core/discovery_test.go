package core

import (
	"path/filepath"
	"testing"

	"orchard/internal/forge"
	"orchard/internal/store"
)

func TestDiscoveredAccounts(t *testing.T) {
	st := store.OpenAt(filepath.Join(t.TempDir(), "state.json"))
	open := func() *Workspace {
		w, err := New(nil, st, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(w.Close)
		return w
	}
	w := open()
	manual := forge.Account{ID: "existing", Kind: forge.GitHub, Host: "github.com", Username: "ALICE"}
	w.state.Accounts = []forge.Account{manual}
	found := []forge.Account{
		{Kind: forge.GitHub, Host: "github.com", Username: "alice", UseCLI: true},
		{Kind: forge.GitHub, Host: "github.com", Username: "bob", UseCLI: true},
		{Kind: forge.GitLab, Host: "git.company", Username: "bob", UseCLI: true},
	}
	w.repos["repo"] = &RepoState{Origin: "https://git.company/group/repo"}
	if n, err := w.importLogins(append(found, found...)); err != nil || n != 2 {
		t.Fatalf("imported %d: %v", n, err)
	}
	if w.Accounts()[0] != manual || len(w.Accounts()) != 3 {
		t.Fatal("manual account replaced or duplicated")
	}
	match, _, ok := w.HostedRepo(w.repos["repo"])
	if !ok || match.ID == "" || !match.UseCLI {
		t.Fatal("missing host match")
	}
	if _, ok := w.creds.sessions[match]; !ok {
		t.Fatal("login was not activated")
	}
	if err := w.RemoveAccount(match.ID); err != nil {
		t.Fatal(err)
	}
	w = open()
	if n, err := w.importLogins(found); err != nil || n != 0 || len(w.Accounts()) != 2 {
		t.Fatalf("disconnected login returned: %d %v", n, err)
	}
	if err := w.linkCLI(match, "synthetic"); err != nil {
		t.Fatal(err)
	}
	if len(w.state.IgnoredCLI) != 0 || w.Accounts()[0] != match {
		t.Fatal("manual reconnect did not restore login")
	}
}
