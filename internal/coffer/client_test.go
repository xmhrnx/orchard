package coffer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"orchard/internal/localipc"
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

func fixtureService(t *testing.T, handler http.Handler) *Service {
	t.Helper()
	path := socketFixture(t)
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: time.Second}
	go func() { _ = srv.Serve(l) }()
	t.Cleanup(func() { srv.Close() })
	tr := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return dialCoffer(ctx, path, func(c net.Conn, name string) error {
			if name != "Coffer" {
				return ErrUntrusted
			}
			return nil
		})
	}}
	s := New(nil)
	s.post = func(ctx context.Context, path string, input, output any) error {
		return exchange(ctx, tr, path, input, output)
	}
	return s
}

func TestLocalConnectionAcrossProjects(t *testing.T) {
	var status atomic.Int32
	var wrong atomic.Bool
	s := fixtureService(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Host != "coffer.local" || r.Header.Get("Content-Type") != "application/json" || r.Header.Values("Authorization") != nil || r.Header.Values("Origin") != nil {
			t.Error("unexpected request")
		}
		switch r.URL.Path {
		case "/v3/status":
			switch status.Load() {
			case 1:
				fmt.Fprint(w, `{"version":2}`)
			case 2:
				http.NotFound(w, r)
			default:
				fmt.Fprint(w, `{"version":3}`)
			}
		case "/v3/lookup":
			var project Project
			_ = json.NewDecoder(r.Body).Decode(&project)
			_ = json.NewEncoder(w).Encode(Metadata{App: project.BundleID, BundleID: project.BundleID, Assets: []AssetSummary{{ID: "jks", Kind: "file"}}})
		case "/v3/values":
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
	if err := s.Check(t.Context()); err != nil {
		t.Fatalf("status check failed: %v", err)
	}
	status.Store(1)
	if err := s.Check(t.Context()); !errors.Is(err, ErrUntrusted) {
		t.Fatalf("wrong version accepted: %v", err)
	}
	status.Store(2)
	if err := s.Check(t.Context()); err == nil {
		t.Fatal("generic 404 was shown as connected")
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
	wrong.Store(true)
	if b, err := s.Fetch(t.Context(), Project{BundleID: "com.example.one"}, []string{"ALIAS"}, []string{"jks"}); err == nil || b.Assets != nil {
		t.Fatal("accepted unexpected asset")
	}
}

func TestRejectImpostorBeforeSendingAnything(t *testing.T) {
	path := socketFixture(t)
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	c, err := dialCoffer(t.Context(), path, localipc.Verify)
	if c != nil || !errors.Is(err, ErrUntrusted) {
		t.Fatalf("accepted fake Coffer: %v", err)
	}
	peer, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	peer.SetReadDeadline(time.Now().Add(time.Second))
	b, err := io.ReadAll(peer)
	if err != nil || len(b) != 0 {
		t.Fatalf("untrusted socket received %d bytes, %v", len(b), err)
	}
}

func TestNoRedirect(t *testing.T) {
	var destination atomic.Int32
	to := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { destination.Add(1) }))
	defer to.Close()
	var served atomic.Int32
	s := fixtureService(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served.Add(1)
		http.Redirect(w, r, to.URL, http.StatusTemporaryRedirect)
	}))
	if err := s.Check(t.Context()); err == nil || destination.Load() != 0 || served.Load() != 1 {
		t.Fatal("redirect followed or accepted")
	}
}

// The default temporary directory on macOS plus the full Go test name
// can exhaust sockaddr_un.sun_path before we even append the socket name.
func socketFixture(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "ipc-") //nolint:usetesting // See above.
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return filepath.Join(dir, "s")
}
