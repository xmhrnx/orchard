package coffer

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRepository(t *testing.T) {
	for _, tc := range []struct{ remote, want string }{
		{"https://alice:some-password@GitHub.com:443/Example/App.git/", "github.com/example/app"},
		{"git@github.com:Example/App.GIT", "github.com/example/app.git"},
		{"ssh://git@GitLab.Com:22/Group/Sub/App.git", "gitlab.com/Group/Sub/App"},
		{"ssh://git@git.example.org:0443/Group/App", "git.example.org:443/Group/App"},
		{"git@code.example.org:Owner/Repo.git", "code.example.org/Owner/Repo"},
		{"https://example.org/Owner%2fSub/Repo", ""},
		{"https://example.org/Owner/../Repo", ""},
		{"file:///home/owner/project", ""},
		{"https://github.com/owner/repo?q=something", ""},
		{"https://github.com/owner//repo", ""},
	} {
		got, err := Repository(tc.remote)
		if got != tc.want || (tc.want == "") != (err != nil) {
			t.Errorf("Repository(%q) = %q, %v; want %q", tc.remote, got, err, tc.want)
		}
	}
}

type testVault map[string][]byte

func (v testVault) Get(k string) ([]byte, error) { return slices.Clone(v[k]), nil }
func (v testVault) Set(k string, b []byte) error { v[k] = slices.Clone(b); return nil }
func (v testVault) Delete(k string) error        { delete(v, k); return nil }

func TestPairedValuesUsePinnedLoopbackAndOnlyApprovedNames(t *testing.T) {
	const repo = "github.com/example/app"
	code := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	token := base64.RawURLEncoding.EncodeToString([]byte("12345678901234567890123456789012"))
	var calls atomic.Int32
	var wrong atomic.Bool
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Origin") != "" || r.TLS.Version != tls.VersionTLS13 {
			t.Error("unexpected transport headers or TLS version")
		}
		switch r.URL.Path {
		case "/v1/pair":
			var got struct{ Code string }
			if json.NewDecoder(r.Body).Decode(&got) != nil || got.Code != code || r.Header.Get("Authorization") != "" {
				t.Error("wrong pairing request")
			}
			_ = json.NewEncoder(w).Encode(pairing{Repository: repo, Token: token, Names: []string{"PASSWORD", "ALIAS"}})
		case "/v1/values":
			var got struct {
				Repository string
				Names      []string
			}
			if json.NewDecoder(r.Body).Decode(&got) != nil || got.Repository != repo ||
				!slices.Equal(got.Names, []string{"PASSWORD", "ALIAS"}) || r.Header.Get("Authorization") != "Bearer "+token {
				t.Error("wrong values request")
			}
			if wrong.Load() {
				fmt.Fprint(w, `{"values":{"PASSWORD":"a","PRIVATE":"unrequested"}}`)
				return
			}
			fmt.Fprint(w, `{"values":{"PASSWORD":"fixture","ALIAS":"upload"}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	srv.StartTLS()
	defer srv.Close()
	cert := base64.RawURLEncoding.EncodeToString(srv.Certificate().Raw)
	raw, _ := json.Marshal(invitation{Endpoint: endpoint, Certificate: cert, Code: code, Repository: repo})
	invite := prefix + base64.RawURLEncoding.EncodeToString(raw)
	vault := testVault{}
	s := New(vault)
	s.post = func(ctx context.Context, cert, path, token string, input, output any) error {
		return exchange(ctx, srv.URL, cert, path, token, input, output)
	}
	if err := s.Pair(t.Context(), "github.com/example/other", invite); err == nil || calls.Load() != 0 {
		t.Fatal("wrong repository submitted the code")
	}
	if err := s.Pair(t.Context(), repo, invite); err != nil {
		t.Fatal(err)
	}
	record := string(vault[credentialKey(repo)])
	if !strings.Contains(record, token) || strings.Contains(record, code) || strings.Contains(record, "fixture") {
		t.Fatal("invalid saved pairing")
	}
	if _, err := s.Values(t.Context(), repo, []string{"PRIVATE"}, nil); err == nil || calls.Load() != 1 {
		t.Fatal("unapproved name was requested")
	}
	v, err := s.Values(t.Context(), repo, []string{"PASSWORD"}, []string{"ALIAS", "PRIVATE"})
	if err != nil || v["PASSWORD"] != "fixture" {
		t.Fatalf("approved exchange failed: %v", err)
	}
	wrong.Store(true)
	if v, err := s.Values(t.Context(), repo, []string{"PASSWORD"}, []string{"ALIAS"}); err == nil || v != nil {
		t.Fatal("accepted wrong response keys")
	}
	if err := s.Forget(repo); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Values(t.Context(), repo, []string{"PASSWORD"}, nil); err != ErrUnpaired {
		t.Fatal("pairing survived forget")
	}
}

func TestNoRedirectOrUnpinnedCertificate(t *testing.T) {
	var destination, served atomic.Int32
	to := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { destination.Add(1) }))
	defer to.Close()
	from := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served.Add(1)
		http.Redirect(w, r, to.URL, http.StatusTemporaryRedirect)
	}))
	defer from.Close()
	bad := base64.RawURLEncoding.EncodeToString([]byte{1, 2, 3})
	if err := exchange(t.Context(), from.URL, bad, "/v1/values", "test", struct{}{}, &struct{}{}); err == nil || served.Load() != 0 {
		t.Fatal("accepted bad certificate")
	}
	cert := base64.RawURLEncoding.EncodeToString(from.Certificate().Raw)
	if err := exchange(t.Context(), from.URL, cert, "/v1/values", "test", struct{}{}, &struct{}{}); err == nil || destination.Load() != 0 || served.Load() != 1 {
		t.Fatal("redirect followed or unexpectedly accepted")
	}
	raw, _ := json.Marshal(invitation{Endpoint: from.URL, Certificate: cert, Code: base64.RawURLEncoding.EncodeToString(make([]byte, 32)), Repository: "github.com/example/app"})
	if _, err := parseInvitation(prefix+base64.RawURLEncoding.EncodeToString(raw), "github.com/example/app"); err == nil {
		t.Fatal("accepted alternate endpoint")
	}
}
