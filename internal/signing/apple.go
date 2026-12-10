package signing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func buildIOS(ctx context.Context, x Executor, src Source, repo, tmp, out string, share bool) error {
	names := []string{IOSProfile}
	if share {
		names = append(names, IOSShare)
	}
	values, err := src.Values(ctx, repo, names, nil)
	if err != nil {
		return err
	}
	profile, err := writeMapping(tmp, "app.mobileprovision", IOSProfile, values[IOSProfile])
	if err != nil {
		return err
	}
	defer os.Remove(profile)
	env := map[string]string{"GIODE_IOS_PROFILE": profile}
	if share {
		ext, err := writeMapping(tmp, "share.mobileprovision", IOSShare, values[IOSShare])
		if err != nil {
			return err
		}
		defer os.Remove(ext)
		env["GIODE_IOS_SHARE_PROFILE"] = ext
	}
	if err := build(x, "ios", out, true, env); err != nil {
		return errors.New("iOS build failed; check the build output and that the profiles' matching identities are installed in Keychain")
	}
	return nil
}

var (
	identityLine = regexp.MustCompile(`(?m)^\s*\d+\) ([A-Fa-f0-9]{40}) "(Developer ID Application: [^"\r\n]+)"\s*$`)
	apiID        = regexp.MustCompile(`^[A-Z0-9]{10}$`)
	issuerID     = regexp.MustCompile(`^[A-Fa-f0-9]{8}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{4}-[A-Fa-f0-9]{12}$`)
)

func developerIdentity(output, selector string) (string, error) {
	seen := map[string]bool{}
	var chosen string
	for _, m := range identityLine.FindAllStringSubmatch(output, -1) {
		if selector != "" && selector != m[2] && !strings.EqualFold(selector, m[1]) {
			continue
		}
		fp := strings.ToUpper(m[1])
		if seen[fp] {
			continue
		}
		seen[fp] = true
		chosen = fp
	}
	switch len(seen) {
	case 1:
		return chosen, nil
	case 0:
		return "", errors.New("no matching valid Developer ID Application identity in Keychain; install it from Coffer on this Mac")
	default:
		return "", errors.New("multiple Developer ID Application identities match; approve GIODE_MACOS_IDENTITY in Coffer with the intended name or fingerprint")
	}
}

func buildMac(ctx context.Context, x Executor, src Source, repo, tmp, target, out string) error {
	// The private certificate stays in Keychain. A Coffer mapping can pick
	// the exact identity when multiple Developer ID keys are installed.
	v, err := src.Values(ctx, repo, []string{NotaryKey, NotaryKeyID, NotaryIssuer}, []string{MacIdentity})
	if err != nil {
		return err
	}
	if !apiID.MatchString(v[NotaryKeyID]) || !issuerID.MatchString(v[NotaryIssuer]) {
		return errors.New("Coffer needs an App Store Connect team API key ID and issuer ID for notarization")
	}
	var ids bytes.Buffer
	if err := x.Run("Checking Developer ID in Keychain", "/usr/bin/security", []string{"find-identity", "-v", "-p", "codesigning"}, nil, false, &ids); err != nil {
		return err
	}
	id, err := developerIdentity(ids.String(), strings.TrimSpace(v[MacIdentity]))
	if err != nil {
		return err
	}
	// Only the public fingerprint reaches Giode and its build scripts.
	app := out
	if target == "dmg" {
		app = filepath.Join(tmp, filepath.Base(strings.TrimSuffix(out, ".dmg"))+".app")
	}
	if err := build(x, "macos", app, true, map[string]string{"GIODE_MACOS_IDENTITY": id}); err != nil {
		return err
	}
	if err := verifyMac(x, "macos", app); err != nil {
		return err
	}
	key, err := writeMapping(tmp, "notary-"+target+".p8", NotaryKey, v[NotaryKey])
	if err != nil {
		return err
	}
	defer os.Remove(key)
	// Notarize and staple the app itself before packaging it. Doing this here
	// also keeps Giode's intermediate app out of the checkout's regular dist.
	archive := filepath.Join(tmp, "notarization-"+target+".zip")
	if err := x.Run("Archiving signed app", "/usr/bin/ditto", []string{"-c", "-k", "--keepParent", app, archive}, nil, false, nil); err != nil {
		return err
	}
	if err := notarize(x, archive, app, key, v[NotaryKeyID], v[NotaryIssuer]); err != nil || target == "macos" {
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
	if err := x.Run("Creating disk image", "/usr/bin/hdiutil", []string{"create", "-format", "UDZO", "-srcfolder",
		stage, "-volname", strings.TrimSuffix(filepath.Base(out), ".dmg"), out}, nil, false, nil); err != nil {
		return err
	}
	if err := x.Run("Signing disk image", "/usr/bin/codesign", []string{"--sign", id, "--timestamp", out}, nil, false, nil); err != nil {
		return err
	}
	if err := verifyMac(x, "dmg", out); err != nil {
		return err
	}
	return notarize(x, out, out, key, v[NotaryKeyID], v[NotaryIssuer])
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

func verifyMac(x Executor, target, path string) error {
	args := []string{"--verify", "--strict"}
	if target == "macos" {
		args = append(args, "--deep")
	}
	return x.Run("Verifying Developer ID signature", "/usr/bin/codesign", append(args, path), nil, false, nil)
}
