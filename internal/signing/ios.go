package signing

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"

	"orchard/internal/coffer"
)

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
	k, err := temporaryKeychain(x, tmp, identities...) //nolint:contextcheck // Cleanup outlives a cancelled build.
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
	if err := os.Mkdir(unpacked, 0o700); err != nil {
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
