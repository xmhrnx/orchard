// Package coffer implements the Coffer–Orchard local signing bridge.
package coffer

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
)

// What can go wrong between Orchard and Coffer, worded for the user.
var (
	ErrUntrusted   = errors.New("could not verify the installed Coffer app")
	ErrOffline     = errors.New("open and unlock Coffer and check Orchard access in Settings")
	ErrNoApp       = errors.New("Coffer has no matching app; check its existing repository link or bundle ID")
	ErrAmbiguous   = errors.New("more than one app in Coffer matches this project")
	ErrUnavailable = errors.New("Coffer could not supply the requested signing inputs; check its stored assets and mappings")
	remoteHost     = regexp.MustCompile(`^[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)+$`)
	remotePart     = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
	namePattern    = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
)

// Vault reads the operating system's secret store.
type Vault interface {
	Get(string) ([]byte, error)
}

// Service talks to the Coffer app running on this computer.
type Service struct {
	vault Vault
	post  func(context.Context, string, any, any) error
}

// New returns a service whose legacy local passwords are read from v.
func New(v Vault) *Service { return &Service{vault: v, post: localRequest} }

// Check verifies the local process and protocol without touching vault data.
func (s *Service) Check(ctx context.Context) error {
	var reply struct {
		Version int `json:"version"`
	}
	if err := s.post(ctx, "/v3/status", struct{}{}, &reply); err != nil {
		return err
	}
	if reply.Version != 3 {
		return ErrUntrusted
	}
	return nil
}

// Lookup finds the app matching project and lists what it stores.
func (s *Service) Lookup(ctx context.Context, project Project) (Metadata, error) {
	var reply Metadata
	err := s.post(ctx, "/v3/lookup", project, &reply)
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
	var reply Bundle
	err := s.post(ctx, "/v3/values", struct {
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

// LocalPassword reads the OS-store password of an Android key Orchard created.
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
