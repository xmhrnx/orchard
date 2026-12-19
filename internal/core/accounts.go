package core

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"orchard/internal/forge"
)

// Accounts returns the connected hosting accounts.
func (w *Workspace) Accounts() []forge.Account { return w.state.Accounts }

// AddAccount verifies a token against the service and, when it works,
// saves the account with the token in the vault. done runs on the UI
// goroutine.
func (w *Workspace) AddAccount(kind forge.Kind, host, username, token string, done func(error)) {
	acc := forge.Account{
		ID:       fmt.Sprintf("%s-%d", kind, time.Now().UnixNano()),
		Kind:     kind,
		Host:     strings.ToLower(strings.TrimSpace(host)),
		Username: strings.TrimSpace(username),
	}
	if acc.Host == "" {
		acc.Host = forge.DefaultHost(kind)
	}
	go func() {
		client, err := forge.New(acc, token)
		if err == nil {
			var login string
			login, err = client.CurrentUser(w.ctx)
			if err == nil && login != "" {
				acc.Username = login
			}
		}
		if err == nil {
			err = w.vault.Set(acc.TokenKey(), []byte(token))
		}
		w.post(func() {
			if err == nil {
				w.state.Accounts = append([]forge.Account{acc}, w.state.Accounts...)
				w.creds.remember(acc, token)
				w.assignCredentials()
				err = w.save()
			}
			done(err)
		})
	}()
}

// AddCLIAccount links a verified CLI login. Cancelling before the UI
// callback prevents an abandoned dialog from saving the account.
func (w *Workspace) AddCLIAccount(kind forge.Kind, host, username string, done func(error)) context.CancelFunc {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		host = forge.DefaultHost(kind)
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "https://"), "/")
	acc := forge.Account{ID: fmt.Sprintf("%s-%d", kind, time.Now().UnixNano()), Kind: kind, Host: host, UseCLI: true}
	if kind == forge.GitHub {
		acc.Username = strings.TrimSpace(username)
	}
	ctx, cancel := context.WithCancel(w.ctx)
	go func() {
		token, err := w.creds.readCLI(ctx, acc)
		if err == nil {
			acc.Username, err = verifyCLI(ctx, acc, token)
		}
		w.post(func() {
			defer cancel()
			if ctx.Err() != nil {
				done(ctx.Err())
				return
			}
			if err == nil {
				err = w.linkCLI(acc, token)
			}
			done(err)
		})
	}()
	return cancel
}

// The most recently linked account takes priority on its host. Reconnecting
// an existing CLI identity keeps its ID, including in the clone browser.
func (w *Workspace) linkCLI(acc forge.Account, token string) error {
	previous := w.state.Accounts
	accounts := make([]forge.Account, 1, len(previous)+1)
	for _, a := range previous {
		if a.UseCLI && a.Kind == acc.Kind && a.Host == acc.Host && strings.EqualFold(a.Username, acc.Username) {
			acc = a
			continue
		}
		accounts = append(accounts, a)
	}
	accounts[0] = acc
	w.state.Accounts = accounts
	ignored := w.state.IgnoredCLI
	w.state.IgnoredCLI = slices.DeleteFunc(slices.Clone(ignored), func(id string) bool { return id == loginKey(acc) })
	if err := w.save(); err != nil {
		w.state.Accounts = previous
		w.state.IgnoredCLI = ignored
		return err
	}
	w.creds.registerCLI(acc, token)
	w.assignCredentials()
	return nil
}

// RemoveAccount forgets an account. CLI logins belong to the external tool.
func (w *Workspace) RemoveAccount(id string) error {
	var kept []forge.Account
	var removed *forge.Account
	for _, a := range w.state.Accounts {
		if a.ID == id {
			removed = &a
			continue
		}
		kept = append(kept, a)
	}
	if removed != nil && removed.UseCLI && !slices.Contains(w.state.IgnoredCLI, loginKey(*removed)) {
		w.state.IgnoredCLI = append(w.state.IgnoredCLI, loginKey(*removed))
	}
	w.state.Accounts = kept
	w.assignCredentials()
	err := w.save()
	if removed != nil && removed.UseCLI {
		w.creds.forgetCLI(*removed)
	} else if removed != nil {
		w.creds.forget(removed.ID)
		err = errors.Join(err, w.vault.Delete(removed.TokenKey()))
	}
	return err
}

// Client resolves the login and builds the API client off the UI goroutine.
func (w *Workspace) Client(acc forge.Account) (forge.Client, error) {
	if acc.UseCLI {
		token, err := w.creds.cliToken(w.ctx, acc)
		if err != nil {
			return nil, err
		}
		return forge.New(acc, token)
	}
	token, err := w.vault.Get(acc.TokenKey())
	if err != nil {
		return nil, fmt.Errorf("no token for %s: %w", acc.Host, err)
	}
	return forge.New(acc, string(token))
}

// HostedRepo finds the account and "owner/name" of a repository's
// origin, for pull request features.
func (w *Workspace) HostedRepo(r *RepoState) (forge.Account, string, bool) {
	loc, ok := forge.ParseRemote(r.Origin)
	if !ok {
		return forge.Account{}, "", false
	}
	acc, ok := forge.MatchAccount(w.state.Accounts, loc)
	return acc, loc.Repo, ok
}

// assignCredentials re-matches every repository with the accounts, after
// one is added or removed, and lets refused repositories try again.
func (w *Workspace) assignCredentials() {
	for _, r := range w.repos {
		w.creds.assign(r.Path, r.Origin, w.state.Accounts)
		r.AuthFailed = false
	}
}
