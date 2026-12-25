package signing

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"software.sslmate.com/src/go-pkcs12"

	"orchard/internal/coffer"
	"orchard/internal/tools"
)

type identity struct {
	key   any
	leaf  *x509.Certificate
	chain []*x509.Certificate
}

func (i identity) fingerprint() string { return fingerprint(i.leaf) }

func fingerprint(cert *x509.Certificate) string {
	// Apple's codesign and provisioning tools address identities by SHA-1
	// fingerprint; this is an identifier, not our TLS trust mechanism.
	sum := sha1.Sum(cert.Raw)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func identityAsset(m coffer.Metadata, role, team string, appleMap ...string) (item, error) {
	a, err := pick(m, role+" signing identities", func(a coffer.AssetSummary) bool {
		d := description(a)
		return a.Kind == "p12" && strings.Contains(d, strings.ToLower(role)) &&
			(team == "" || !mentionsOtherTeam(a.Detail, team))
	})
	if err != nil {
		return item{}, err
	}
	if a.ID != "" {
		return item{asset: a}, nil
	}
	if n := mapping(m, appleMap...); n != "" {
		return item{name: n}, nil
	}
	return item{}, errors.New("Coffer has no matching " + role + " .p12 signing identity")
}

func mentionsOtherTeam(detail, team string) bool {
	// Coffer's parsed detail uses “certificate kind · TEAMID”.
	for part := range strings.SplitSeq(detail, "·") {
		if part = strings.TrimSpace(part); apiID.MatchString(part) && part != team {
			return true
		}
	}
	return false
}

func fetchIdentity(ctx context.Context, src Source, p coffer.Project, m coffer.Metadata, input item) (identity, error) {
	var names, assets []string
	input.add(&names, &assets)
	passName := ""
	if input.name != "" {
		passName = mapping(m, "P12_PASSWORD", "MACOS_CERT_PASSWORD", "IOS_CERT_PASSWORD")
		if passName != "" {
			names = append(names, passName)
		}
	}
	b, err := src.Fetch(ctx, p, names, assets)
	if err != nil {
		return identity{}, err
	}
	defer b.Clear()
	raw, err := input.data(b)
	if err != nil {
		return identity{}, err
	}
	defer clear(raw)
	pass := b.Assets[input.asset.ID].Password
	if input.name != "" {
		pass = b.Values[passName]
	}
	key, leaf, chain, err := pkcs12.DecodeChain(raw, pass)
	if err != nil || leaf == nil || key == nil {
		return identity{}, errors.New("could not open the signing .p12 using its Coffer password")
	}
	now := time.Now()
	if now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
		return identity{}, errors.New("the Coffer signing certificate is expired or not yet valid")
	}
	return identity{key, leaf, chain}, nil
}

func matchesTeam(cert *x509.Certificate, team string) bool {
	return team == "" || slices.Contains(cert.Subject.OrganizationalUnit, team)
}

type signingKeychain struct {
	team  string
	path  string
	env   map[string]string
	close func()
}

// The original .p12 password is used only in Go. Apple's security tool sees a
// fresh throwaway password for a short-lived rewrapped file and keychain.
func temporaryKeychain(x Executor, parent string, ids ...identity) (signingKeychain, error) {
	dir, err := os.MkdirTemp(parent, "keychain-")
	if err != nil {
		return signingKeychain{}, err
	}
	chain := filepath.Join(dir, "release.keychain-db")
	remove := func() {
		// A stopped build's executor is cancelled. Remove the keychain
		// using a separate, bounded call before deleting its private folder.
		if runtime.GOOS == "darwin" {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = exec.CommandContext(ctx, "/usr/bin/security", "delete-keychain", chain).Run()
		}
		_ = os.RemoveAll(dir)
	}
	success := false
	defer func() {
		if !success {
			remove()
		}
	}()
	var random [24]byte
	if _, err := rand.Read(random[:]); err != nil {
		return signingKeychain{}, err
	}
	pass := hex.EncodeToString(random[:])
	clear(random[:])
	security := func(label string, args ...string) error {
		return x.Run(label, "/usr/bin/security", args, nil, false, nil)
	}
	if err := security("Creating temporary signing keychain", "create-keychain", "-p", pass, chain); err != nil {
		return signingKeychain{}, err
	}
	if err := security("Unlocking temporary signing keychain", "unlock-keychain", "-p", pass, chain); err != nil {
		return signingKeychain{}, err
	}
	if err := security("Configuring temporary signing keychain", "set-keychain-settings", "-lut", "21600", chain); err != nil {
		return signingKeychain{}, err
	}
	for _, i := range ids {
		raw, err := pkcs12.LegacyDES.Encode(i.key, i.leaf, i.chain, pass)
		if err != nil {
			return signingKeychain{}, errors.New("could not prepare the Coffer identity for Apple Keychain")
		}
		file, err := stageData(dir, "identity.p12", raw)
		clear(raw)
		if err != nil {
			return signingKeychain{}, err
		}
		err = security("Importing Coffer signing identity", "import", file, "-k", chain, "-f", "pkcs12", "-P", pass, "-T", "/usr/bin/codesign")
		_ = os.Remove(file)
		if err != nil {
			return signingKeychain{}, err
		}
	}
	if err := security("Authorizing codesign for this temporary keychain", "set-key-partition-list", "-S", "apple-tool:,apple:,codesign:", "-s", "-k", pass, chain); err != nil {
		return signingKeychain{}, err
	}
	var report bytes.Buffer
	if err := x.Run("Checking imported signing identities", "/usr/bin/security", []string{"find-identity", "-v", "-p", "codesigning", chain}, nil, false, &report); err != nil {
		return signingKeychain{}, err
	}
	for _, i := range ids {
		if !strings.Contains(strings.ToUpper(report.String()), i.fingerprint()) {
			return signingKeychain{}, errors.New("macOS did not accept the imported Coffer identity; check certificate validity and Apple's intermediate certificates")
		}
	}
	// Giode invokes codesign by name. Pin its signing invocations to the
	// temporary keychain, without replacing the user's default keychain.
	const shim = `#!/bin/sh
for arg in "$@"; do
  if [ "$arg" = "--sign" ]; then
    exec /usr/bin/codesign --keychain "$ORCHARD_SIGNING_KEYCHAIN" "$@"
  fi
done
exec /usr/bin/codesign "$@"
`
	if err := os.WriteFile(filepath.Join(dir, "codesign"), []byte(shim), 0o700); err != nil {
		return signingKeychain{}, err
	}
	success = true
	return signingKeychain{path: chain, env: map[string]string{
		"PATH":                     dir + string(os.PathListSeparator) + tools.SearchPath(),
		"ORCHARD_SIGNING_KEYCHAIN": chain,
	}, close: remove}, nil
}
