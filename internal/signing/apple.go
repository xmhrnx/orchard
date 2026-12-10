package signing

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"howett.net/plist"

	"orchard/internal/coffer"
)

func profileInput(m coffer.Metadata, bundle string, share bool) (item, error) {
	name := IOSProfile
	if share {
		name = IOSShare
	}
	if n := mapping(m, name); n != "" {
		return item{name: n}, nil
	}
	eligible := func(a coffer.AssetSummary) bool {
		if a.Kind != "profile" {
			return false
		}
		return slices.ContainsFunc(a.Platforms, func(p string) bool { return strings.EqualFold(p, "iOS") }) ||
			(len(a.Platforms) == 0 && strings.EqualFold(filepath.Ext(a.Filename), ".mobileprovision"))
	}
	match := func(a coffer.AssetSummary) bool {
		for _, s := range strings.FieldsFunc(description(a), func(r rune) bool { return r == ' ' || r == '·' || r == '(' || r == ')' || r == ':' || r == '/' }) {
			if s == strings.ToLower(bundle) {
				return true
			}
		}
		return false
	}
	a, err := pick(m, "iOS provisioning profiles for "+bundle, func(a coffer.AssetSummary) bool { return eligible(a) && match(a) })
	if err != nil {
		return item{}, err
	}
	if a.ID == "" && !share {
		a, err = pick(m, "iOS provisioning profiles", eligible)
	}
	if err != nil {
		return item{}, err
	}
	if a.ID == "" {
		return item{}, errors.New("Coffer has no iOS provisioning profile for " + bundle)
	}
	return item{asset: a}, nil
}

func profileCertificate(x Executor, path, bundle string) (*x509.Certificate, error) {
	var decoded bytes.Buffer
	defer func() { clear(decoded.Bytes()) }()
	if err := x.Run("Reading iOS provisioning profile", "/usr/bin/security", []string{"cms", "-D", "-i", path}, nil, false, &decoded); err != nil {
		return nil, err
	}
	var p struct {
		Certificates [][]byte  `plist:"DeveloperCertificates"`
		Expires      time.Time `plist:"ExpirationDate"`
		Entitlements struct {
			AppID string `plist:"application-identifier"`
		} `plist:"Entitlements"`
	}
	if _, err := plist.Unmarshal(decoded.Bytes(), &p); err != nil || len(p.Certificates) == 0 || !p.Expires.After(time.Now()) {
		return nil, errors.New("Coffer returned an invalid or expired iOS provisioning profile")
	}
	_, actual, ok := strings.Cut(p.Entitlements.AppID, ".")
	if !ok || actual != bundle {
		return nil, errors.New("the Coffer provisioning profile does not match bundle ID " + bundle)
	}
	cert, err := x509.ParseCertificate(p.Certificates[0])
	if err != nil {
		return nil, errors.New("invalid certificate in the iOS provisioning profile")
	}
	// Giode app signing uses the first certificate in the profile.
	return cert, nil
}

func iosIdentity(ctx context.Context, src Source, p coffer.Project, m coffer.Metadata, cert *x509.Certificate) (identity, error) {
	var role string
	for _, r := range []string{"Apple Development", "Apple Distribution", "iPhone Developer", "iPhone Distribution"} {
		if strings.HasPrefix(cert.Subject.CommonName, r+":") {
			role = r
			break
		}
	}
	if role == "" {
		return identity{}, errors.New("iOS requires an Apple development or distribution identity, not Developer ID")
	}
	team := m.TeamID
	if len(cert.Subject.OrganizationalUnit) > 0 {
		team = cert.Subject.OrganizationalUnit[0]
	}
	in, err := identityAsset(m, role, team, "IOS_CERT_BASE64", "BUILD_CERTIFICATE_BASE64")
	if err != nil {
		return identity{}, err
	}
	id, err := fetchIdentity(ctx, src, p, m, in)
	if err != nil {
		return identity{}, err
	}
	if !bytes.Equal(id.leaf.Raw, cert.Raw) {
		return identity{}, errors.New("the .p12 from Coffer is not the signing identity in the iOS provisioning profile")
	}
	return id, nil
}

func buildIOS(ctx context.Context, x Executor, src Source, p coffer.Project, m coffer.Metadata, tmp, out, bundle string, share bool) error {
	if bundle == "" {
		return errors.New("Giode's app.id is required for an iOS build")
	}
	base, err := profileInput(m, bundle, false)
	if err != nil {
		return err
	}
	var names, assets []string
	base.add(&names, &assets)
	var ext item
	if share {
		ext, err = profileInput(m, bundle+".share", true)
		if err != nil {
			return err
		}
		ext.add(&names, &assets)
	}
	b, err := src.Fetch(ctx, p, names, assets)
	if err != nil {
		return err
	}
	defer b.Clear()
	put := func(in item, file string) (string, error) {
		raw, err := in.data(b)
		if err != nil {
			return "", err
		}
		defer clear(raw)
		return stageData(tmp, file, raw)
	}
	profile, err := put(base, "app.mobileprovision")
	if err != nil {
		return err
	}
	defer os.Remove(profile)
	cert, err := profileCertificate(x, profile, bundle)
	if err != nil {
		return err
	}
	id, err := iosIdentity(ctx, src, p, m, cert)
	if err != nil {
		return err
	}
	identities := []identity{id}
	var shareProfile string
	if share {
		shareProfile, err = put(ext, "share.mobileprovision")
		if err != nil {
			return err
		}
		defer os.Remove(shareProfile)
		shareCert, err := profileCertificate(x, shareProfile, bundle+".share")
		if err != nil {
			return err
		}
		if !bytes.Equal(cert.Raw, shareCert.Raw) {
			shareID, err := iosIdentity(ctx, src, p, m, shareCert)
			if err != nil {
				return err
			}
			identities = append(identities, shareID)
		}
	}
	k, err := temporaryKeychain(x, tmp, identities...)
	if err != nil {
		return err
	}
	defer k.close()
	k.env["GIODE_IOS_PROFILE"] = profile
	k.env["GIODE_IOS_SHARE_PROFILE"] = shareProfile
	if err := build(x, "ios", out, true, k.env); err != nil {
		return err
	}
	unpacked := filepath.Join(tmp, "ipa-check")
	if err := os.Mkdir(unpacked, 0700); err != nil {
		return err
	}
	if err := x.Run("Opening IPA to verify its signature", "/usr/bin/ditto", []string{"-x", "-k", out, unpacked}, nil, false, nil); err != nil {
		return err
	}
	apps, err := filepath.Glob(filepath.Join(unpacked, "Payload", "*.app"))
	if err != nil || len(apps) != 1 {
		return errors.New("the IPA does not contain exactly one app")
	}
	if err := verifySigned(x, "iOS app", apps[0], id.fingerprint(), true); err != nil {
		return err
	}
	if share {
		extensions, err := filepath.Glob(filepath.Join(apps[0], "PlugIns", "*.appex"))
		if err != nil || len(extensions) != 1 {
			return errors.New("the IPA does not contain exactly one share extension")
		}
		return verifySigned(x, "iOS share extension", extensions[0], identities[len(identities)-1].fingerprint(), true)
	}
	return nil
}

var (
	apiID    = regexp.MustCompile(`^[A-Z0-9]{10}$`)
	issuerID = regexp.MustCompile(`^[A-Fa-f0-9]{8}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{12}$`)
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
	keychain, err := temporaryKeychain(x, tmp, id)
	return keychain, id.fingerprint(), err
}

func notaryKey(ctx context.Context, src Source, p coffer.Project, m coffer.Metadata, tmp, target string) (key, id, issuer string, err error) {
	in := item{name: mapping(m, NotaryKey)}
	var names, assets []string
	if in.name == "" {
		in.asset, err = pick(m, "App Store Connect API keys", func(a coffer.AssetSummary) bool { return a.Kind == "apikey" })
		if err != nil {
			return "", "", "", err
		}
		if in.asset.ID == "" {
			return "", "", "", errors.New("Coffer has no App Store Connect team API key for notarization")
		}
	} else {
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
	key, keyID, issuer, err := notaryKey(ctx, src, p, m, tmp, target)
	if err != nil {
		return err
	}
	defer os.Remove(key)
	archive := filepath.Join(tmp, "notarization-"+target+".zip")
	if err := x.Run("Archiving signed app", "/usr/bin/ditto", []string{"-c", "-k", "--keepParent", app, archive}, nil, false, nil); err != nil {
		return err
	}
	if err := notarize(x, archive, app, key, keyID, issuer); err != nil || target == "macos" {
		return err
	}
	stage := filepath.Join(tmp, "disk-image")
	if err := os.Mkdir(stage, 0700); err != nil {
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
	return notarize(x, out, out, key, keyID, issuer)
}

func verifySigned(x Executor, label, path, id string, deep bool) error {
	if deep {
		// Verify the whole bundle without pinning nested code to the
		// parent's certificate (an iOS extension can have its own).
		if err := x.Run("Verifying "+label+" and its nested signatures", "/usr/bin/codesign",
			[]string{"--verify", "--strict", "--deep", path}, nil, true, nil); err != nil {
			return err
		}
	}
	// codesign(1), SPECIFYING REQUIREMENTS: a leading "=" marks inline
	// source. Without it, -R treats the requirement text as a file path.
	// This command has no credentials, so show Apple's diagnostics.
	args := []string{"--verify", "--strict", "-R", `=certificate leaf = H"` + id + `"`, path}
	return x.Run("Verifying "+label+" uses the Coffer signing identity", "/usr/bin/codesign", args, nil, true, nil)
}

func notarize(x Executor, archive, out, key, keyID, issuer string) error {
	var report bytes.Buffer
	if err := x.Run("Submitting to Apple notarization", "/usr/bin/xcrun", []string{"notarytool", "submit", archive,
		"--key", key, "--key-id", keyID, "--issuer", issuer, "--wait", "--output-format", "json"}, nil, false, &report); err != nil {
		return err
	}
	if err := acceptedNotarization(&report); err != nil {
		return err
	}
	if err := x.Run("Stapling Apple's notarization ticket", "/usr/bin/xcrun", []string{"stapler", "staple", out}, nil, false, nil); err != nil {
		return err
	}
	return x.Run("Validating the notarization ticket", "/usr/bin/xcrun", []string{"stapler", "validate", out}, nil, false, nil)
}

func acceptedNotarization(r io.Reader) error {
	var result struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r).Decode(&result); err != nil || result.Status != "Accepted" {
		return errors.New("Apple did not confirm notarization; the artifact was not published")
	}
	return nil
}
