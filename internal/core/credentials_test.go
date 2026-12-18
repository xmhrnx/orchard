package core

import (
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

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

	cred, err := c.lookup(t.Context(), "/r/https")
	if err != nil || cred.Host != "gitlab.work.example" || cred.User != "oauth2" || cred.Token != "glpat-123" {
		t.Fatalf("https repo credential = %+v, %v", cred, err)
	}
	if cred, _ := c.lookup(t.Context(), "/r/port"); cred.Host != "gitlab.work.example:8443" {
		t.Errorf("port lost from scoped host: %+v", cred)
	}
	for _, dir := range []string{"/r/ssh", "/r/other", "/r/unknown"} {
		if cred, err := c.lookup(t.Context(), dir); err != nil || cred.Token != "" {
			t.Errorf("%s got a credential", dir)
		}
	}
	c.lookup(t.Context(), "/r/https")
	if vault.reads != 1 {
		t.Errorf("vault read %d times, want once", vault.reads)
	}
}

type pausedVault struct {
	memVault
	reads  atomic.Int32
	resume chan struct{}
}

func (v *pausedVault) Get(_ string) ([]byte, error) {
	v.reads.Add(1)
	<-v.resume
	return []byte("old"), nil
}

func TestCredentialReadDoesNotOverrideAccountChange(t *testing.T) {
	for _, test := range []struct {
		name string
		want string
	}{
		{"saved", "new"},
		{"forgotten", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				acc := forge.Account{ID: "work", Host: "example.org"}
				v := &pausedVault{resume: make(chan struct{})}
				store := newCredentialStore(v)
				// Two repositories on the same host refresh simultaneously.
				results := make(chan string, 2)
				for range 2 {
					go func() {
						token, _ := store.token(acc)
						results <- token
					}()
				}
				synctest.Wait()
				if test.want == "" {
					store.forget(acc.ID)
				} else {
					store.remember(acc, test.want)
				}
				close(v.resume)
				for range 2 {
					if got := <-results; got != test.want {
						t.Error("in-flight read used obsolete token")
					}
				}
				if token, ok := store.token(acc); token != test.want || ok != (test.want != "") {
					t.Error("in-flight read overwrote account change")
				}
				if n := v.reads.Load(); n != 1 {
					t.Errorf("vault read %d times for the same account", n)
				}
			})
		})
	}
}

func TestCloneCredentialIsScopedToAccountHost(t *testing.T) {
	acc := forge.Account{Kind: forge.GitLab, Host: "git.example.org:8443"}
	c := newCredentialStore(memVault{acc.TokenKey(): []byte("token")})
	for _, remote := range []string{
		"https://other.example.org/user/project",
		"https://git.example.org:8443@other.example.org/user/project",
		"https://git.example.org:8444/user/project",
		"http://git.example.org:8443/user/project",
		"git@git.example.org:user/project",
	} {
		if cred, err := c.cloneCredential(t.Context(), remote, acc); err != nil || cred != nil {
			t.Errorf("credential was attached to %q", remote)
		}
	}
	cred, err := c.cloneCredential(t.Context(), "https://git.example.org:8443/user/project", acc)
	if err != nil || cred == nil || cred.Host != acc.Host || cred.User != acc.GitUser() || cred.Token != "token" {
		t.Error("missing credential for the account's HTTPS host")
	}
}
