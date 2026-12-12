package signing

import (
	"bytes"
	"context"
	"crypto/x509"
	"errors"
	"path/filepath"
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
