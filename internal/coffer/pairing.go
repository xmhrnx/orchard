package coffer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

const prefix = "coffer-orchard-v2."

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

func validToken(s string) bool {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return err == nil && len(raw) == 32
}
