package core

import (
	"errors"
	"testing"

	"orchard/internal/forge"
)

type countingVault struct {
	memVault
	reads int
}

func (v *countingVault) Get(name string) ([]byte, error) {
	v.reads++
	if t, ok := v.memVault[name]; ok {
		return t, nil
	}
	return nil, errors.New("not found")
}

func TestCredentialsFollowTheOriginHost(t *testing.T) {
	work := forge.Account{ID: "w", Kind: forge.GitLab, Host: "gitlab.work.example"}
	vault := &countingVault{memVault: memVault{work.TokenKey(): []byte("glpat-123")}}
	c := newCredentialStore(vault)
	accounts := []forge.Account{work}
	c.assign("/r/https", "https://gitlab.work.example/team/app.git", accounts)
	c.assign("/r/port", "https://gitlab.work.example:8443/team/app.git", accounts)
	c.assign("/r/ssh", "git@gitlab.work.example:team/app.git", accounts)
	c.assign("/r/other", "https://github.com/me/x.git", accounts)

	cred, ok := c.lookup("/r/https")
	if !ok || cred.Host != "gitlab.work.example" || cred.User != "oauth2" || cred.Token != "glpat-123" {
		t.Fatalf("https repo credential = %+v, %v", cred, ok)
	}
	if cred, _ := c.lookup("/r/port"); cred.Host != "gitlab.work.example:8443" {
		t.Errorf("port lost from scoped host: %+v", cred)
	}
	for _, dir := range []string{"/r/ssh", "/r/other", "/r/unknown"} {
		if _, ok := c.lookup(dir); ok {
			t.Errorf("%s got a credential", dir)
		}
	}
	c.lookup("/r/https")
	if vault.reads != 1 {
		t.Errorf("vault read %d times, want once", vault.reads)
	}
}
