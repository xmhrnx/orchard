// Package coffer implements the Coffer–Orchard v2 loopback signing bridge.
package coffer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const endpoint = "https://127.0.0.1:17643"
const prefix = "coffer-orchard-v2."
const maxReply = (32 << 20) + 4096

var (
	ErrUnpaired    = errors.New("Coffer is not paired; use Coffer in the Orchard sidebar")
	ErrRevoked     = errors.New("Coffer rejected this pairing; pair again using a fresh code")
	ErrOffline     = errors.New("Coffer is unreachable; open and unlock it, or pair again if its certificate changed")
	ErrNoApp       = errors.New("Coffer has no matching app; check its existing repository link or bundle ID")
	ErrAmbiguous   = errors.New("more than one app in Coffer matches this project")
	ErrUnavailable = errors.New("Coffer could not supply the requested signing inputs; check its stored assets and mappings")
	remoteHost     = regexp.MustCompile(`^[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)+$`)
	remotePart     = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	namePattern    = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
)

// Repository identifies the configured fetch remote, not a name supplied by
// project files. Support both URL and Git's SCP-style SSH remotes.
func Repository(remote string) (string, error) {
	bad := errors.New("Coffer needs a Git fetch remote with a host and owner/repository path")
	remote = strings.TrimSpace(remote)
	if !strings.Contains(remote, "://") {
		host, path, ok := strings.Cut(remote, ":")
		if !ok || strings.ContainsAny(host, "/\\") || strings.ContainsAny(path, "?#%") {
			return "", bad
		}
		remote = "ssh://" + host + "/" + strings.TrimPrefix(path, "/")
	}
	u, err := url.Parse(remote)
	if err != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" {
		return "", bad
	}
	host := strings.ToLower(u.Hostname())
	if !remoteHost.MatchString(host) {
		return "", bad
	}
	defaultPort := map[string]string{"https": "443", "http": "80", "ssh": "22", "git+ssh": "22", "git": "9418"}[u.Scheme]
	if defaultPort == "" {
		return "", bad
	}
	port := u.Port()
	if port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return "", bad
		}
		port = strconv.FormatUint(n, 10)
		if port != defaultPort {
			host += ":" + port
		}
	}
	path := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/"), ".git")
	parts := strings.Split(path, "/")
	if len(parts) < 2 || len(host)+len(path)+1 > 512 {
		return "", bad
	}
	for _, part := range parts {
		if part == "." || part == ".." || !remotePart.MatchString(part) {
			return "", bad
		}
	}
	if strings.EqualFold(u.Hostname(), "github.com") {
		path = strings.ToLower(path)
	}
	return host + "/" + path, nil
}

type Vault interface {
	Get(string) ([]byte, error)
	Set(string, []byte) error
	Delete(string) error
}

type Service struct {
	vault Vault
	post  func(context.Context, string, string, string, any, any) error
}

func New(v Vault) *Service { return &Service{vault: v, post: request} }

type invitation struct {
	Endpoint    string `json:"endpoint"`
	Certificate string `json:"certificate"`
	Code        string `json:"code"`
}

type pairing struct {
	Certificate string `json:"certificate"`
	Token       string `json:"token"`
}

// The v2 token is global. Old per-repository v1 records are never used.
const credentialKey = "coffer-orchard-v2"

type Project struct {
	Repository string `json:"repository,omitempty"`
	BundleID   string `json:"bundle_id,omitempty"`
}

type Metadata struct {
	App      string         `json:"app"`
	BundleID string         `json:"bundle_id"`
	TeamID   string         `json:"team_id"`
	Names    []string       `json:"names"`
	Assets   []AssetSummary `json:"assets"`
}

type AssetSummary struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Filename  string    `json:"filename"`
	Detail    string    `json:"detail"`
	Shared    bool      `json:"shared"`
	Platforms []string  `json:"platforms"`
	Expires   time.Time `json:"expires"`
}

type Asset struct {
	Kind     string `json:"kind"`
	Data     []byte `json:"data"`
	Password string `json:"password"`
	KeyID    string `json:"key_id"`
	IssuerID string `json:"issuer_id"`
}

type Bundle struct {
	Values map[string]string `json:"values"`
	Assets map[string]Asset  `json:"assets"`
}

func (b Bundle) Clear() {
	for _, a := range b.Assets {
		clear(a.Data)
	}
	clear(b.Assets)
	clear(b.Values)
}

func parseInvitation(code string) (invitation, error) {
	bad := errors.New("invalid Coffer pairing code; create a new code in Coffer's sidebar")
	encoded, ok := strings.CutPrefix(strings.TrimSpace(code), prefix)
	if !ok || len(encoded) > 16<<10 {
		return invitation{}, bad
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	defer clear(raw)
	var inv invitation
	if err != nil || json.Unmarshal(raw, &inv) != nil || inv.Endpoint != endpoint || !validToken(inv.Code) {
		return invitation{}, bad
	}
	return inv, nil
}

// Pair redeems one invitation for all projects in the unlocked vault.
func (s *Service) Pair(ctx context.Context, code string) error {
	inv, err := parseInvitation(code)
	if err != nil {
		return err
	}
	var p pairing
	err = s.post(ctx, inv.Certificate, "/v2/pair", "", struct {
		Code string `json:"code"`
	}{inv.Code}, &p)
	if err != nil {
		return err
	}
	if !validToken(p.Token) {
		return errors.New("Coffer returned an invalid pairing; create a new code")
	}
	p.Certificate = inv.Certificate
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	defer clear(raw)
	if err := s.vault.Set(credentialKey, raw); err != nil {
		return errors.New("could not save the pairing in the system credential store; unlock it and create a new Coffer code")
	}
	return nil
}

func (s *Service) Forget() error {
	if err := s.vault.Delete(credentialKey); err != nil {
		return errors.New("could not remove the pairing from the system credential store")
	}
	return nil
}

func (s *Service) load() (pairing, error) {
	var p pairing
	raw, err := s.vault.Get(credentialKey)
	if err != nil {
		return pairing{}, errors.New("can't read Orchard’s pairing from the system credential store")
	}
	if json.Unmarshal(raw, &p) != nil || !validToken(p.Token) || p.Certificate == "" {
		return pairing{}, ErrUnpaired
	}
	return p, nil
}

// Check uses an authenticated, metadata-only lookup. Coffer v2 checks the
// token before resolving a project, so no match still proves a connection.
func (s *Service) Check(ctx context.Context) error {
	_, err := s.Lookup(ctx, Project{BundleID: "app.orchard.local.connection-probe"})
	if errors.Is(err, ErrNoApp) || errors.Is(err, ErrAmbiguous) {
		return nil
	}
	return err
}

func (s *Service) Lookup(ctx context.Context, project Project) (Metadata, error) {
	p, err := s.load()
	if err != nil {
		return Metadata{}, err
	}
	var reply Metadata
	err = s.post(ctx, p.Certificate, "/v2/lookup", p.Token, project, &reply)
	if err == nil && reply.App == "" {
		err = errors.New("Coffer returned invalid app metadata")
	}
	return reply, err
}

var assetIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// Fetch retrieves exactly the selected values and assets for one project.
func (s *Service) Fetch(ctx context.Context, project Project, names, assets []string) (Bundle, error) {
	if n := len(names) + len(assets); n == 0 || n > 32 ||
		!unique(names, func(s string) bool { return len(s) <= 255 && namePattern.MatchString(s) }) ||
		!unique(assets, assetIDPattern.MatchString) {
		return Bundle{}, errors.New("invalid Coffer build request")
	}
	p, err := s.load()
	if err != nil {
		return Bundle{}, err
	}
	var reply Bundle
	err = s.post(ctx, p.Certificate, "/v2/values", p.Token, struct {
		Project
		Names  []string `json:"names,omitempty"`
		Assets []string `json:"assets,omitempty"`
	}{project, names, assets}, &reply)
	if err != nil || !exact(reply.Values, names) || !exact(reply.Assets, assets) {
		reply.Clear()
		if err == nil {
			err = errors.New("Coffer did not return exactly the requested signing inputs")
		}
		return Bundle{}, err
	}
	return reply, nil
}

func exact[V any](got map[string]V, keys []string) bool {
	if len(got) != len(keys) {
		return false
	}
	for _, key := range keys {
		if _, ok := got[key]; !ok {
			return false
		}
	}
	return true
}

func unique(values []string, valid func(string) bool) bool {
	seen := make(map[string]bool, len(values))
	for _, v := range values {
		if seen[v] || !valid(v) {
			return false
		}
		seen[v] = true
	}
	return true
}

// Local Android keys created by Orchard have a separate OS-store password.
// This does not add any credentials to Coffer or modify its matched app.
func (s *Service) LocalPassword(projectKey string) (string, error) {
	b, err := s.vault.Get(androidKey(projectKey))
	if err != nil || len(b) == 0 {
		return "", errors.New("no saved password for the locally generated keystore")
	}
	return string(b), nil
}

func androidKey(project string) string {
	return fmt.Sprintf("orchard-local-android-%x", sha256.Sum256([]byte(project)))
}

func validToken(s string) bool {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return err == nil && len(raw) == 32
}

func transport(cert string) (*http.Transport, error) {
	der, err := base64.RawURLEncoding.Strict().DecodeString(cert)
	if err != nil {
		return nil, errors.New("invalid Coffer certificate; pair again")
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, errors.New("invalid Coffer certificate; pair again")
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	return &http.Transport{
		// A nil Proxy deliberately ignores all proxy environment settings.
		DisableKeepAlives: true,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			RootCAs:    roots,
			VerifyConnection: func(cs tls.ConnectionState) error {
				if len(cs.PeerCertificates) == 0 || !bytes.Equal(cs.PeerCertificates[0].Raw, leaf.Raw) {
					return errors.New("Coffer certificate mismatch")
				}
				return nil
			},
		},
	}, nil
}

func request(ctx context.Context, cert, path, token string, input, output any) error {
	return exchange(ctx, endpoint, cert, path, token, input, output)
}

// exchange's origin parameter permits a separate ephemeral loopback port in tests.
func exchange(ctx context.Context, origin, cert, path, token string, input, output any) error {
	tr, err := transport(cert)
	if err != nil {
		return err
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	limit := 16 << 10
	if path == storeKeystorePath {
		limit = base64.StdEncoding.EncodedLen(MaxKeystoreBytes) + 2048
	}
	body, err := json.Marshal(input)
	defer clear(body)
	if err != nil || len(body) > limit {
		return errors.New("invalid Coffer request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, origin+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("invalid Coffer request")
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrOffline
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return ErrRevoked
	case http.StatusForbidden, http.StatusNotFound, http.StatusConflict:
		// Only typed application errors prove that an authenticated lookup
		// reached the vault. A generic HTTP 404 is not a status success.
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 256))
		write := path == prepareKeystorePath || path == storeKeystorePath
		switch {
		case write && res.StatusCode == http.StatusForbidden && string(msg) == "pair Orchard again to allow importing secrets\n":
			return ErrWriteDenied
		case write && res.StatusCode == http.StatusConflict && string(msg) == "an existing secret or file would be replaced\n":
			return ErrImportConflict
		case write && res.StatusCode == http.StatusConflict && string(msg) == "keystore preparation expired or no longer matches the app\n":
			return ErrImportExpired
		case res.StatusCode == http.StatusForbidden:
			return errors.New("Coffer refused the request (HTTP 403)")
		case res.StatusCode == http.StatusNotFound && string(msg) == "no matching app\n":
			return ErrNoApp
		case res.StatusCode == http.StatusConflict && string(msg) == "more than one app matches\n":
			return ErrAmbiguous
		case res.StatusCode == http.StatusConflict:
			return ErrUnavailable
		}
		if write {
			return ErrWriteUnsupported
		}
		return errors.New("Coffer v2 endpoint not found; update Coffer and pair again")
	case http.StatusServiceUnavailable:
		return ErrOffline
	default:
		return fmt.Errorf("Coffer rejected the request (HTTP %d)", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxReply+1))
	defer clear(raw)
	if err != nil || len(raw) > maxReply || json.Unmarshal(raw, output) != nil {
		return errors.New("invalid signing response from Coffer")
	}
	return nil
}
