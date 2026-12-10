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

func TestOnePairingForTwoProjectsAndLiveStatus(t *testing.T) {
	code := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	token := base64.RawURLEncoding.EncodeToString([]byte("12345678901234567890123456789012"))
	var pairs, status atomic.Int32
	var wrong atomic.Bool
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Origin") != "" || r.TLS.Version != tls.VersionTLS13 {
			t.Error("unexpected transport headers or TLS version")
		}
		if r.URL.Path == "/v2/pair" {
			pairs.Add(1)
			var got struct{ Code string }
			if json.NewDecoder(r.Body).Decode(&got) != nil || got.Code != code || r.Header.Get("Authorization") != "" {
				t.Error("wrong pairing request")
			}
			_ = json.NewEncoder(w).Encode(pairing{Token: token})
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+token {
			t.Error("wrong global bearer token")
		}
		switch r.URL.Path {
		case "/v2/lookup":
			var project Project
			_ = json.NewDecoder(r.Body).Decode(&project)
			if project.BundleID == "app.orchard.local.connection-probe" {
				switch status.Load() {
				case 1:
					http.Error(w, "not authorized", 401)
				case 2:
					http.NotFound(w, r)
				default:
					http.Error(w, "no matching app", 404)
				}
				return
			}
			_ = json.NewEncoder(w).Encode(Metadata{App: project.BundleID, BundleID: project.BundleID, Assets: []AssetSummary{{ID: "jks", Kind: "file"}}})
		case "/v2/values":
			var got struct {
				Project
				Names, Assets []string
			}
			if json.NewDecoder(r.Body).Decode(&got) != nil || !slices.Equal(got.Names, []string{"ALIAS"}) || !slices.Equal(got.Assets, []string{"jks"}) {
				t.Error("wrong scope of signing request")
			}
			if wrong.Load() {
				fmt.Fprint(w, `{"values":{"ALIAS":"foo"},"assets":{"unrequested":{"kind":"file","data":"QQ=="}}}`)
				return
			}
			_ = json.NewEncoder(w).Encode(Bundle{Values: map[string]string{"ALIAS": "upload"}, Assets: map[string]Asset{"jks": {Kind: "file", Data: []byte(got.BundleID), Password: "fixture-only"}}})
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	srv.StartTLS()
	defer srv.Close()
	cert := base64.RawURLEncoding.EncodeToString(srv.Certificate().Raw)
	raw, _ := json.Marshal(invitation{Endpoint: endpoint, Certificate: cert, Code: code})
	invite := prefix + base64.RawURLEncoding.EncodeToString(raw)
	vault := testVault{}
	s := New(vault)
	s.post = func(ctx context.Context, cert, path, token string, input, output any) error {
		return exchange(ctx, srv.URL, cert, path, token, input, output)
	}
	if err := s.Check(t.Context()); err != ErrUnpaired {
		t.Fatalf("expected no pairing: %v", err)
	}
	if err := s.Pair(t.Context(), invite); err != nil {
		t.Fatal(err)
	}
	if err := s.Check(t.Context()); err != nil {
		t.Fatalf("authenticated no-match should be connected: %v", err)
	}
	status.Store(1)
	if err := s.Check(t.Context()); err != ErrRevoked {
		t.Fatalf("revocation not detected: %v", err)
	}
	status.Store(2)
	if err := s.Check(t.Context()); err == nil {
		t.Fatal("generic 404 was shown as connected")
	}
	record := string(vault[credentialKey])
	if len(vault) != 1 || !strings.Contains(record, token) || strings.Contains(record, code) || strings.Contains(record, "fixture") {
		t.Fatal("invalid saved pairing")
	}
	for _, p := range []Project{
		{Repository: "github.com/example/one", BundleID: "com.example.one"},
		{Repository: "github.com/example/two", BundleID: "com.example.two"},
	} {
		m, err := s.Lookup(t.Context(), p)
		if err != nil || m.BundleID != p.BundleID {
			t.Fatalf("lookup: %v", err)
		}
		b, err := s.Fetch(t.Context(), p, []string{"ALIAS"}, []string{"jks"})
		if err != nil || string(b.Assets["jks"].Data) != p.BundleID || b.Assets["jks"].Password != "fixture-only" {
			t.Fatalf("wrong signing inputs: %v", err)
		}
		b.Clear()
	}
	if pairs.Load() != 1 {
		t.Fatal("each project did not share one pairing")
	}
	wrong.Store(true)
	if b, err := s.Fetch(t.Context(), Project{BundleID: "com.example.one"}, []string{"ALIAS"}, []string{"jks"}); err == nil || b.Assets != nil {
		t.Fatal("accepted unexpected asset")
	}
	if err := s.Forget(); err != nil {
		t.Fatal(err)
	}
	if err := s.Check(t.Context()); err != ErrUnpaired {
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
	if err := exchange(t.Context(), from.URL, bad, "/v2/values", "test", struct{}{}, &struct{}{}); err == nil || served.Load() != 0 {
		t.Fatal("accepted bad certificate")
	}
	cert := base64.RawURLEncoding.EncodeToString(from.Certificate().Raw)
	if err := exchange(t.Context(), from.URL, cert, "/v2/values", "test", struct{}{}, &struct{}{}); err == nil || destination.Load() != 0 || served.Load() != 1 {
		t.Fatal("redirect followed or unexpectedly accepted")
	}
	raw, _ := json.Marshal(invitation{Endpoint: from.URL, Certificate: cert, Code: base64.RawURLEncoding.EncodeToString(make([]byte, 32))})
	if _, err := parseInvitation(prefix + base64.RawURLEncoding.EncodeToString(raw)); err == nil {
		t.Fatal("accepted alternate endpoint")
	}
}
