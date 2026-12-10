package signing

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"howett.net/plist"
	"software.sslmate.com/src/go-pkcs12"

	"orchard/internal/coffer"
)

func fixtureIdentity(t *testing.T, commonName, password string) ([]byte, *x509.Certificate) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	c := &x509.Certificate{
		SerialNumber: big.NewInt(42),
		Subject:      pkix.Name{CommonName: commonName, OrganizationalUnit: []string{"TEAMABC123"}},
		NotBefore:    time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, c, c, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	data, err := pkcs12.Modern.Encode(key, cert, nil, password)
	if err != nil {
		t.Fatal(err)
	}
	return data, cert
}

func TestMacBuildUsesCofferIdentityAndNotaryKey(t *testing.T) {
	const vaultPassword = "fixture-coffer-password"
	const keyFixture = "fixture-private-notary-file"
	raw, cert := fixtureIdentity(t, "Developer ID Application: Orchard Test", vaultPassword)
	const keyID = "KEYABC1234"
	const issuer = "89bc336d-3003-44ac-9f67-c5bcfc35311c"
	meta := coffer.Metadata{TeamID: "TEAMABC123", Assets: []coffer.AssetSummary{
		{ID: "developer", Kind: "p12", Detail: "Developer ID Application · TEAMABC123"},
		{ID: "notary", Kind: "apikey"},
		{ID: "ios", Kind: "p12", Detail: "Apple Distribution · TEAMABC123"},
	}}
	var fetched []string
	project := coffer.Project{Repository: "github.com/example/app", BundleID: "com.example.app"}
	src := &fakeSource{fetch: func(p coffer.Project, names, assets []string) (coffer.Bundle, error) {
		if p != project || len(names) != 0 || len(assets) != 1 {
			t.Fatal("unexpected Coffer asset request")
		}
		fetched = append(fetched, assets[0])
		switch assets[0] {
		case "developer":
			return coffer.Bundle{Assets: map[string]coffer.Asset{"developer": {Kind: "p12", Data: slices.Clone(raw), Password: vaultPassword}}}, nil
		case "notary":
			return coffer.Bundle{Assets: map[string]coffer.Asset{"notary": {Kind: "apikey", Data: []byte(keyFixture), KeyID: keyID, IssuerID: issuer}}}, nil
		default:
			t.Fatal("unrelated certificate requested")
			return coffer.Bundle{}, nil
		}
	}}
	var imported, signed, integrity, verified, submitted, stapled bool
	var transient string
	x := testExecutor{t, func(bin string, args []string, env map[string]string, show bool, w io.Writer) error {
		for _, arg := range args {
			if strings.Contains(arg, vaultPassword) || strings.Contains(arg, keyFixture) {
				t.Fatal("vault secret in command arguments")
			}
		}
		switch {
		case bin == "/usr/bin/security" && args[0] == "import":
			p12, err := os.ReadFile(args[1])
			if err != nil {
				t.Fatal(err)
			}
			_, leaf, _, err := pkcs12.DecodeChain(p12, args[slices.Index(args, "-P")+1])
			if err != nil || !bytes.Equal(leaf.Raw, cert.Raw) {
				t.Fatal("import did not contain the Coffer identity")
			}
			imported = true
		case bin == "/usr/bin/security" && args[0] == "find-identity":
			_, _ = io.WriteString(w, fingerprint(cert))
		case bin == "giode":
			if !imported || env["GIODE_MACOS_IDENTITY"] != fingerprint(cert) || env["ORCHARD_SIGNING_KEYCHAIN"] == "" {
				t.Fatal("Giode did not get the imported identity")
			}
			signed = true
		case bin == "/usr/bin/codesign":
			if !signed || !show {
				t.Fatal("signature checks must run after signing and show diagnostics")
			}
			if slices.Contains(args, "--deep") {
				if slices.Contains(args, "-R") {
					t.Fatal("nested signatures must not be pinned to the parent identity")
				}
				integrity = true
				break
			}
			if !integrity || !slices.Equal(args, []string{"--verify", "--strict", "-R", `=certificate leaf = H"` + fingerprint(cert) + `"`, "App.app"}) {
				t.Fatalf("missing literal certificate requirement: %v", args)
			}
			verified = true
		case bin == "/usr/bin/xcrun" && args[0] == "notarytool":
			transient = args[slices.Index(args, "--key")+1]
			data, err := os.ReadFile(transient)
			if !verified || err != nil || string(data) != keyFixture || !slices.Contains(args, keyID) || !slices.Contains(args, issuer) {
				t.Fatal("notarization did not get the Coffer key")
			}
			submitted = true
			_, _ = io.WriteString(w, `{"status":"Accepted"}`)
		case bin == "/usr/bin/xcrun" && args[1] == "staple":
			if !submitted {
				t.Fatal("stapling before submission")
			}
			stapled = true
		}
		return nil
	}}
	if err := buildMac(t.Context(), x, src, project, meta, t.TempDir(), "macos", "App.app"); err != nil {
		t.Fatal(err)
	}
	if !stapled || !slices.Equal(fetched, []string{"developer", "notary"}) {
		t.Fatal("mac signing stages incomplete")
	}
	if _, err := os.Stat(transient); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("private notarization key was retained")
	}
}

func TestIOSRejectsP12ThatDoesNotMatchProfile(t *testing.T) {
	_, profileCert := fixtureIdentity(t, "Apple Distribution: Profile", "fixture")
	raw, _ := fixtureIdentity(t, "Apple Distribution: Different", "fixture")
	project := coffer.Project{BundleID: "com.example.app"}
	meta := coffer.Metadata{Assets: []coffer.AssetSummary{
		{ID: "profile", Kind: "profile", Platforms: []string{"iOS"}},
		{ID: "distribution", Kind: "p12", Detail: "Apple Distribution · TEAMABC123"},
	}}
	src := &fakeSource{fetch: func(_ coffer.Project, names, assets []string) (coffer.Bundle, error) {
		if len(names) != 0 || len(assets) != 1 {
			t.Fatal("unexpected Coffer inputs")
		}
		switch assets[0] {
		case "profile":
			return coffer.Bundle{Assets: map[string]coffer.Asset{"profile": {Kind: "profile", Data: []byte("fixture profile")}}}, nil
		case "distribution":
			return coffer.Bundle{Assets: map[string]coffer.Asset{"distribution": {Kind: "p12", Data: slices.Clone(raw), Password: "fixture"}}}, nil
		default:
			return coffer.Bundle{}, errors.New("unexpected asset")
		}
	}}
	x := testExecutor{t, func(bin string, args []string, _ map[string]string, _ bool, w io.Writer) error {
		if bin != "/usr/bin/security" || args[0] != "cms" {
			t.Fatal("mismatched identity reached signing")
		}
		p := map[string]any{
			"DeveloperCertificates": [][]byte{profileCert.Raw},
			"ExpirationDate":        time.Now().Add(time.Hour),
			"Entitlements":          map[string]any{"application-identifier": "TEAMABC123.com.example.app"},
		}
		raw, err := plist.Marshal(p, plist.XMLFormat)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(raw)
		return nil
	}}
	tmp := t.TempDir()
	if err := buildIOS(t.Context(), x, src, project, meta, tmp, filepath.Join(tmp, "App.ipa"), project.BundleID, false); err == nil || !strings.Contains(err.Error(), "not the signing identity") {
		t.Fatalf("expected identity mismatch, got %v", err)
	}
	if files, err := os.ReadDir(tmp); err != nil || len(files) != 0 {
		t.Fatal("profile files remained after failure", err)
	}
}
