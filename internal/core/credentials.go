package core

import (
	"net/url"
	"strings"
	"sync"

	"orchard/internal/forge"
	"orchard/internal/gitx"
)

// credentialStore answers git's "which token for this repository?" from
// any goroutine: each repository with an HTTPS origin on a connected
// account's host uses that account's token. Tokens are read from the
// vault once and kept in memory, so the system keychain isn't asked on
// every fetch.
type credentialStore struct {
	vault  Vault
	mu     sync.RWMutex
	repos  map[string]repoCredential
	tokens map[string]string
}

// repoCredential is the account a repository authenticates with, and
// the host (with port) its origin uses.
type repoCredential struct {
	account forge.Account
	host    string
}

func newCredentialStore(v Vault) *credentialStore {
	return &credentialStore{vault: v, repos: map[string]repoCredential{}, tokens: map[string]string{}}
}

// lookup is the gitx.CredentialFunc.
func (c *credentialStore) lookup(dir string) (gitx.Credential, bool) {
	c.mu.RLock()
	rc, ok := c.repos[dir]
	c.mu.RUnlock()
	if !ok {
		return gitx.Credential{}, false
	}
	token, ok := c.token(rc.account)
	if !ok {
		return gitx.Credential{}, false
	}
	return gitx.Credential{Host: rc.host, User: rc.account.GitUser(), Token: token}, true
}

// token returns an account's token, reading the vault the first time.
func (c *credentialStore) token(acc forge.Account) (string, bool) {
	c.mu.RLock()
	t, ok := c.tokens[acc.ID]
	c.mu.RUnlock()
	if ok {
		return t, t != ""
	}
	raw, err := c.vault.Get(acc.TokenKey())
	t = string(raw)
	if err != nil {
		t = ""
	}
	c.mu.Lock()
	c.tokens[acc.ID] = t
	c.mu.Unlock()
	return t, t != ""
}

// remember caches a token just saved.
func (c *credentialStore) remember(acc forge.Account, token string) {
	c.mu.Lock()
	c.tokens[acc.ID] = token
	c.mu.Unlock()
}

// forget drops an account's cached token.
func (c *credentialStore) forget(accountID string) {
	c.mu.Lock()
	delete(c.tokens, accountID)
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

// matchCredential finds the account for an HTTPS origin. SSH origins
// use the user's keys, so they get none.
func matchCredential(origin string, accounts []forge.Account) (repoCredential, bool) {
	u, err := url.Parse(strings.TrimSpace(origin))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return repoCredential{}, false
	}
	for _, a := range accounts {
		if strings.EqualFold(a.Host, u.Hostname()) || strings.EqualFold(a.Host, u.Host) {
			return repoCredential{account: a, host: u.Host}, true
		}
	}
	return repoCredential{}, false
}

// cloneCredential is the credential for cloning url with an account.
func cloneCredential(rawURL string, acc forge.Account, token string) *gitx.Credential {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || token == "" {
		return nil
	}
	return &gitx.Credential{Host: u.Host, User: acc.GitUser(), Token: token}
}
