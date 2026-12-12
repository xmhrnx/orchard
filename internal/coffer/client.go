// Package coffer implements the Coffer–Orchard v2 loopback signing bridge.
package coffer

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
)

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
