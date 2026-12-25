package signing

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"orchard/internal/coffer"
)

func macIdentity(ctx context.Context, x Executor, src Source, p coffer.Project, m coffer.Metadata, tmp string) (signingKeychain, string, error) {
	in, err := identityAsset(m, "Developer ID Application", m.TeamID, "MACOS_CERT_BASE64", "BUILD_CERTIFICATE_BASE64")
	if err != nil {
		return signingKeychain{}, "", err
	}
	id, err := fetchIdentity(ctx, src, p, m, in)
	if err != nil {
		return signingKeychain{}, "", err
	}
	if !strings.HasPrefix(id.leaf.Subject.CommonName, "Developer ID Application:") || !matchesTeam(id.leaf, m.TeamID) {
		return signingKeychain{}, "", errors.New("the Coffer .p12 is not a Developer ID Application identity for this team")
	}
	keychain, err := temporaryKeychain(x, tmp, id) //nolint:contextcheck // Cleanup outlives a cancelled build.
	for _, team := range id.leaf.Subject.OrganizationalUnit {
		if apiID.MatchString(team) {
			keychain.team = team
			break
		}
	}
	return keychain, id.fingerprint(), err
}

func notaryKey(ctx context.Context, src Source, p coffer.Project, m coffer.Metadata, in item, tmp, target string) (key, id, issuer string, err error) {
	var names, assets []string
	if in.name != "" {
		if mapping(m, NotaryKeyID) == "" || mapping(m, NotaryIssuer) == "" {
			return "", "", "", errors.New("Coffer's mapped notarization key needs its key ID and issuer ID")
		}
		names = append(names, NotaryKeyID, NotaryIssuer)
	}
	in.add(&names, &assets)
	b, err := src.Fetch(ctx, p, names, assets)
	if err != nil {
		return "", "", "", err
	}
	defer b.Clear()
	if in.asset.ID != "" {
		a := b.Assets[in.asset.ID]
		id, issuer = a.KeyID, a.IssuerID
	} else {
		id, issuer = b.Values[NotaryKeyID], b.Values[NotaryIssuer]
	}
	if !apiID.MatchString(id) || !issuerID.MatchString(issuer) {
		return "", "", "", errors.New("Coffer needs an App Store Connect team API key ID and issuer ID for notarization")
	}
	raw, err := in.data(b)
	if err != nil {
		return "", "", "", err
	}
	defer clear(raw)
	key, err = stageData(tmp, "notary-"+target+".p8", raw)
	return key, id, issuer, err
}

func buildMac(ctx context.Context, x Executor, src Source, p coffer.Project, m coffer.Metadata, tmp, target, out string) error {
	plan, err := notaryCredentials(m)
	if err != nil {
		return err
	}
	k, id, err := macIdentity(ctx, x, src, p, m, tmp)
	if err != nil {
		return err
	}
	defer k.close()
	k.env["GIODE_MACOS_IDENTITY"] = id
	app := out
	if target == "dmg" {
		app = filepath.Join(tmp, filepath.Base(strings.TrimSuffix(out, ".dmg"))+".app")
	}
	x.Log("Giode signs the app first. Orchard handles notarization after verification.")
	if err := build(x, "macos", app, true, k.env); err != nil {
		return err
	}
	if err := verifySigned(x, "macOS app", app, id, true); err != nil {
		return err
	}
	auth, cleanup, err := prepareNotary(ctx, x, src, p, m, plan, k, tmp, target)
	if err != nil {
		return err
	}
	defer cleanup()
	archive := filepath.Join(tmp, "notarization-"+target+".zip")
	if err := x.Run("Archiving signed app", "/usr/bin/ditto", []string{"-c", "-k", "--keepParent", app, archive}, nil, false, nil); err != nil {
		return err
	}
	if err := notarize(x, archive, app, auth); err != nil || target == "macos" {
		return err
	}
	stage := filepath.Join(tmp, "disk-image")
	if err := os.Mkdir(stage, 0o700); err != nil {
		return err
	}
	if err := x.Run("Staging notarized app", "/usr/bin/ditto", []string{app, filepath.Join(stage, filepath.Base(app))}, nil, false, nil); err != nil {
		return err
	}
	if err := os.Symlink("/Applications", filepath.Join(stage, "Applications")); err != nil {
		return err
	}
	if err := x.Run("Creating disk image", "/usr/bin/hdiutil", []string{"create", "-format", "UDZO", "-srcfolder", stage, "-volname", strings.TrimSuffix(filepath.Base(out), ".dmg"), out}, nil, false, nil); err != nil {
		return err
	}
	if err := x.Run("Signing disk image", "/usr/bin/codesign", []string{"--keychain", k.path, "--sign", id, "--timestamp", out}, nil, false, nil); err != nil {
		return err
	}
	if err := verifySigned(x, "disk image", out, id, false); err != nil {
		return err
	}
	return notarize(x, out, out, auth)
}
