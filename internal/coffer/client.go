// Package coffer implements the Coffer–Orchard v1 loopback signing bridge.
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
	"slices"
	"strconv"
	"strings"
	"time"
)

const endpoint = "https://127.0.0.1:17643"
const prefix = "coffer-orchard-v1."
const maxReply = (32 << 20) + 4096

var (
	ErrUnpaired = errors.New("no readable Coffer pairing for this repository; connect it from Giode tools")
	remoteHost  = regexp.MustCompile(`^[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)+$`)
	remotePart  = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	namePattern = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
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
	if host == "github.com" {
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
	Repository  string `json:"repository"`
}
type pairing struct {
	Repository  string   `json:"repository"`
	Certificate string   `json:"certificate"`
	Token       string   `json:"token"`
	Names       []string `json:"names"`
}

func credentialKey(repo string) string {
	return fmt.Sprintf("coffer-orchard-v1-%x", sha256.Sum256([]byte(repo)))
}

func parseInvitation(code, repo string) (invitation, error) {
	bad := errors.New("invalid Coffer pairing code")
	encoded, ok := strings.CutPrefix(strings.TrimSpace(code), prefix)
	if !ok || len(encoded) > 16<<10 {
		return invitation{}, bad
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
	var inv invitation
	if err != nil || json.Unmarshal(raw, &inv) != nil || inv.Endpoint != endpoint || !validToken(inv.Code) {
		return invitation{}, bad
	}
	if inv.Repository != repo {
		return invitation{}, fmt.Errorf("this Coffer code is not for %s; create a code for that repository", repo)
	}
	return inv, nil
}

// Pair redeems a one-use invitation only for the remote the user chose.
func (s *Service) Pair(ctx context.Context, repo, code string) error {
	inv, err := parseInvitation(code, repo)
	if err != nil {
		return err
	}
	var p pairing
	err = s.post(ctx, inv.Certificate, "/v1/pair", "", struct {
		Code string `json:"code"`
	}{inv.Code}, &p)
	if err != nil {
		return err
	}
	if p.Repository != repo || !validToken(p.Token) || !validNames(p.Names) {
		return errors.New("Coffer returned an invalid pairing; create a new code")
	}
	p.Certificate = inv.Certificate
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	defer clear(raw)
	if err := s.vault.Set(credentialKey(repo), raw); err != nil {
		return errors.New("could not save the pairing in the system credential store; unlock it and create a new Coffer code")
	}
	return nil
}

func (s *Service) Forget(repo string) error {
	if err := s.vault.Delete(credentialKey(repo)); err != nil {
		return errors.New("could not remove the pairing from the system credential store")
	}
	return nil
}

func (s *Service) load(repo string) (pairing, error) {
	var p pairing
	raw, err := s.vault.Get(credentialKey(repo))
	if err != nil || json.Unmarshal(raw, &p) != nil || p.Repository != repo || !validToken(p.Token) || !validNames(p.Names) {
		return pairing{}, ErrUnpaired
	}
	return p, nil
}

// Values fetches all required names together. Optional names are requested
// only if explicitly approved in the saved pairing, such as an Android alias.
func (s *Service) Values(ctx context.Context, repo string, required, optional []string) (map[string]string, error) {
	p, err := s.load(repo)
	if err != nil {
		return nil, err
	}
	for _, n := range required {
		if !slices.Contains(p.Names, n) {
			return nil, fmt.Errorf("Coffer has not approved %s for this repository; update the grant and pair again", n)
		}
	}
	names := slices.Clone(required)
	for _, n := range optional {
		if slices.Contains(p.Names, n) {
			names = append(names, n)
		}
	}
	if !validNames(names) {
		return nil, errors.New("invalid Coffer build request")
	}
	var reply struct {
		Values map[string]string `json:"values"`
	}
	err = s.post(ctx, p.Certificate, "/v1/values", p.Token, struct {
		Repository string   `json:"repository"`
		Names      []string `json:"names"`
	}{repo, names}, &reply)
	if err != nil {
		return nil, err
	}
	if len(reply.Values) != len(names) {
		return nil, errors.New("Coffer did not return exactly the requested signing values")
	}
	for _, name := range names {
		if _, ok := reply.Values[name]; !ok {
			return nil, errors.New("Coffer did not return exactly the requested signing values")
		}
	}
	return reply.Values, nil
}

func validToken(s string) bool {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return err == nil && len(raw) == 32
}

func validNames(names []string) bool {
	if len(names) == 0 || len(names) > 32 {
		return false
	}
	seen := make(map[string]bool)
	for _, n := range names {
		if len(n) > 255 || seen[n] || !namePattern.MatchString(n) {
			return false
		}
		seen[n] = true
	}
	return true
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
	body, err := json.Marshal(input)
	if err != nil || len(body) > 16<<10 {
		return errors.New("invalid Coffer request")
	}
	defer clear(body)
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
		return errors.New("could not securely connect to Coffer; open and unlock it, or pair again if its certificate changed")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return errors.New("Coffer rejected the pairing or grant; check the approved names and pair again")
	case http.StatusConflict:
		return errors.New("Coffer signing values are unavailable; check the mappings and provisioning profile in Coffer")
	case http.StatusServiceUnavailable:
		return errors.New("Coffer is busy or locked; unlock it and try again")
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
