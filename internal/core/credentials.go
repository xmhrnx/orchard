package core

import (
	"context"
	"net/url"
	"strings"
	"sync"

	"orchard/internal/forge"
	"orchard/internal/gitx"
)

// credentialStore answers git's "which token for this repository?" from
// any goroutine: each repository with an HTTPS origin on a connected
// account's host uses that account's token. Manual tokens are read from the
// vault once and kept in memory, so the system keychain isn't asked on
// every fetch.
type credentialStore struct {
	vault    Vault
	mu       sync.RWMutex
	repos    map[string]repoCredential
	tokens   map[string]tokenEntry
	sessions map[forge.Account]*cliSession
	readCLI  func(context.Context, forge.Account) (string, error)
}

// repoCredential is the account a repository authenticates with, and
// the host (with port) its origin uses.
type repoCredential struct {
	account forge.Account
	host    string
}

func newCredentialStore(v Vault) *credentialStore {
	return &credentialStore{
		vault:    v,
		repos:    make(map[string]repoCredential),
		tokens:   make(map[string]tokenEntry),
		sessions: make(map[forge.Account]*cliSession),
		readCLI:  forge.CLIToken,
	}
}

// lookup is the gitx.CredentialFunc.
func (c *credentialStore) lookup(ctx context.Context, dir string) (gitx.Credential, error) {
	c.mu.RLock()
	rc, ok := c.repos[dir]
	c.mu.RUnlock()
	if !ok {
		return gitx.Credential{}, nil
	}
	return c.gitCredential(ctx, rc)
}

func (c *credentialStore) gitCredential(ctx context.Context, rc repoCredential) (gitx.Credential, error) {
	var token string
	if rc.account.UseCLI {
		var err error
		token, err = c.cliToken(ctx, rc.account)
		if err != nil {
			return gitx.Credential{}, err
		}
	} else {
		token, _ = c.token(rc.account)
	}
	return gitx.Credential{Host: rc.host, User: rc.account.GitUser(), Token: token}, nil
}

// A pending read is shared by all repositories using the same account.
type tokenEntry struct {
	value   string
	pending chan struct{}
}

func (c *credentialStore) token(acc forge.Account) (string, bool) {
	c.mu.Lock()
	entry, cached := c.tokens[acc.ID]
	if !cached {
		entry.pending = make(chan struct{})
		c.tokens[acc.ID] = entry
	}
	c.mu.Unlock()

	if entry.pending == nil {
		return entry.value, entry.value != ""
	}
	if cached {
		<-entry.pending
	} else {
		// The first reader owns pending. Do not hold the lock during vault
		// I/O or overwrite an account saved or removed while it was running.
		raw, err := c.vault.Get(acc.TokenKey())
		c.mu.Lock()
		if c.tokens[acc.ID].pending == entry.pending {
			var token string
			if err == nil {
				token = string(raw)
			}
			c.tokens[acc.ID] = tokenEntry{value: token}
		}
		close(entry.pending)
		c.mu.Unlock()
	}
	c.mu.RLock()
	token := c.tokens[acc.ID].value
	c.mu.RUnlock()
	return token, token != ""
}

// remember caches a token just saved.
func (c *credentialStore) remember(acc forge.Account, token string) {
	c.mu.Lock()
	c.tokens[acc.ID] = tokenEntry{value: token}
	c.mu.Unlock()
}

// forget prevents pending lookups from reading a token during its deletion.
func (c *credentialStore) forget(accountID string) {
	c.mu.Lock()
	c.tokens[accountID] = tokenEntry{}
	c.mu.Unlock()
}

// assign records which account, if any, a repository's origin uses.
func (c *credentialStore) assign(dir, origin string, accounts []forge.Account) {
	rc, ok := matchCredential(origin, accounts)
	c.mu.Lock()
	defer c.mu.Unlock()
	if ok {
		c.repos[dir] = rc
	} else {
		delete(c.repos, dir)
	}
}

// release forgets repositories that are no longer tracked.
func (c *credentialStore) release(dirs ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, dir := range dirs {
		delete(c.repos, dir)
	}
}

// matchCredential finds the account for an HTTPS origin. SSH origins
// use the user's keys, so they get none.
func matchCredential(origin string, accounts []forge.Account) (repoCredential, bool) {
	u, err := url.Parse(strings.TrimSpace(origin))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return repoCredential{}, false
	}
	for _, a := range accounts {
		if strings.EqualFold(a.Host, u.Host) || (!a.UseCLI && strings.EqualFold(a.Host, u.Hostname())) {
			return repoCredential{account: a, host: u.Host}, true
		}
	}
	return repoCredential{}, false
}

// Catalog entries can point outside the account's host. Check the URL
// before requesting credentials, including for SSH clones.
func (c *credentialStore) cloneCredential(ctx context.Context, rawURL string, acc forge.Account) (*gitx.Credential, error) {
	if acc.Host == "" {
		acc.Host = forge.DefaultHost(acc.Kind)
	}
	rc, ok := matchCredential(rawURL, []forge.Account{acc})
	if !ok {
		return nil, nil
	}
	cred, err := c.gitCredential(ctx, rc)
	if err != nil || cred.Token == "" {
		return nil, err
	}
	return &cred, nil
}
