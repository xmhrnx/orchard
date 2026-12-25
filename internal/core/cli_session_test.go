package core

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"orchard/internal/forge"
	"orchard/internal/store"
)

type cliTransport func(*http.Request) (*http.Response, error)

func (f cliTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCLIAccount(t *testing.T) {
	for _, kind := range []forge.Kind{forge.GitHub, forge.GitLab} {
		t.Run(kind.Title(), func(t *testing.T) {
			// Exercise the real forge clients with a local stand-in for the provider.
			host, api, base := "github.com", "api.github.com", ""
			if kind == forge.GitLab {
				host, api, base = "git.work:8443", "git.work:8443", "/api/v4"
			}
			token, username := "test-credential", "alice"
			original := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = original })
			http.DefaultTransport = cliTransport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Scheme != "https" || r.URL.Host != api || r.Header.Get("Authorization") != "Bearer "+token {
					return nil, errors.New("incorrect authentication or endpoint")
				}
				body := "[]"
				switch r.URL.Path {
				case base + "/user":
					body = `{"login":"` + username + `","username":"` + username + `"}`
				case "/user/repos", "/api/v4/projects":
				default:
					return nil, errors.New("unexpected API request")
				}
				return &http.Response{StatusCode: http.StatusOK, Request: r, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			l := make(loop, 8)
			st := store.OpenAt(filepath.Join(t.TempDir(), "state.json"))
			open := func() *Workspace {
				// A nil vault also detects any unexpected system-store access.
				w, err := New(l.post, st, nil)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(w.Close)
				w.creds.readCLI = func(_ context.Context, a forge.Account) (string, error) {
					if a.Host != host || a.Kind != kind {
						return "", errors.New("wrong login")
					}
					if token == "" {
						return "", errors.New("signed out")
					}
					return token, nil
				}
				return w
			}
			w := open()
			connect := func() {
				finished := false
				w.AddCLIAccount(kind, "https://"+strings.ToUpper(host)+"/", "", func(err error) {
					if err != nil {
						t.Fatal(err)
					}
					finished = true
				})
				l.until(t, func() bool { return finished })
			}
			connect()
			acc := w.Accounts()[0]
			if !acc.UseCLI || acc.Username != "alice" || acc.Host != host {
				t.Fatalf("incorrect login metadata: %+v", acc)
			}
			connect()
			if len(w.Accounts()) != 1 || w.Accounts()[0] != acc {
				t.Fatal("reconnection duplicated the account")
			}
			data, err := os.ReadFile(st.Path())
			if err != nil || strings.Contains(string(data), token) {
				t.Fatal("expected only account metadata on disk")
			}
			w.Close()
			w = open()
			origin := "https://" + host + "/team/project.git"
			got, _, ok := w.HostedRepo(&RepoState{Origin: origin})
			if !ok || got != acc {
				t.Fatal("account did not survive restart")
			}
			w.creds.assign("work", origin, w.Accounts())
			client, err := w.Client(acc)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = client.Repositories(t.Context()); err != nil {
				t.Fatal(err)
			}
			token = "rotated"
			cred, err := w.creds.lookup(t.Context(), "work")
			if err != nil || cred.Token != token || cred.User != acc.GitUser() || cred.Host != host {
				t.Fatal("HTTPS Git did not use rotated credential")
			}
			clone, err := w.creds.cloneCredential(t.Context(), origin, acc)
			if err != nil || clone == nil || *clone != cred {
				t.Fatal("wrong clone credential")
			}
			token, username = "switched", "someone-else"
			if _, err = w.Client(acc); err == nil {
				t.Fatal("API accepted a different user")
			}
			if cred, err = w.creds.lookup(t.Context(), "work"); err == nil || cred.Token != "" {
				t.Fatal("Git accepted a different user")
			}
			token = ""
			if _, err = w.Client(acc); err == nil {
				t.Fatal("reused credential after logout")
			}
			for _, url := range []string{"git@github.com:team/project", "https://other.example/team/project", "https://" + host + "0/team/project"} {
				if c, err := w.creds.cloneCredential(t.Context(), url, acc); c != nil || err != nil {
					t.Fatal("consulted CLI for unrelated clone")
				}
			}
			if err := w.RemoveAccount(acc.ID); err != nil {
				t.Fatal(err)
			}
			if _, err = w.Client(acc); !errors.Is(err, errDisconnected) {
				t.Fatal("stale account still usable")
			}
			if len(open().Accounts()) != 0 {
				t.Fatal("disconnect not saved")
			}
		})
	}
}

func TestConcurrentCLIReadAndDisconnect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newCredentialStore(nil)
		acc := forge.Account{ID: "work", Kind: forge.GitHub, Host: "github.com", UseCLI: true}
		c.registerCLI(acc, "sample")
		resume := make(chan struct{})
		var reads atomic.Int32
		c.readCLI = func(context.Context, forge.Account) (string, error) { reads.Add(1); <-resume; return "sample", nil }
		results := make(chan error, 2)
		for range 2 {
			go func() { _, err := c.cliToken(t.Context(), acc); results <- err }()
		}
		synctest.Wait()
		c.forgetCLI(acc)
		close(resume)
		for range 2 {
			if err := <-results; !errors.Is(err, errDisconnected) {
				t.Error("used disconnected account")
			}
		}
		if reads.Load() != 1 {
			t.Error("CLI lookup not shared")
		}
	})
}

func TestCancelCLIAccount(t *testing.T) {
	l := make(loop, 1)
	w, err := New(l.post, store.OpenAt(filepath.Join(t.TempDir(), "state.json")), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	w.creds.readCLI = func(ctx context.Context, _ forge.Account) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	}
	var result error
	cancel := w.AddCLIAccount(forge.GitHub, "", "", func(err error) { result = err })
	cancel()
	l.until(t, func() bool { return result != nil })
	if !errors.Is(result, context.Canceled) || len(w.Accounts()) != 0 {
		t.Fatal("cancellation did not stop sign-in")
	}
}
