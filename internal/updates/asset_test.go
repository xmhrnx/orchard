package updates

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func fixture(name, body string) asset {
	return asset{Name: name, State: "uploaded", Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(body))), Size: int64(len(body))}
}

func TestPackageSelection(t *testing.T) {
	cases := map[target]string{
		{"dmg", "amd64"}:   "Orchard-1.0.8-universal.dmg",
		{"dmg", "arm64"}:   "Orchard-1.0.8-universal.dmg",
		{"setup", "amd64"}: "Orchard-1.0.8-amd64-setup.exe",
		{"setup", "arm64"}: "Orchard-1.0.8-arm64-setup.exe",
		{"rpm", "amd64"}:   "orchard-1.0.8-11.x86_64.rpm",
		{"rpm", "arm64"}:   "orchard-1.0.8-11.aarch64.rpm",
		{"deb", "amd64"}:   "orchard_1.0.8-11_amd64.deb",
		{"deb", "arm64"}:   "orchard_1.0.8-11_arm64.deb",
	}
	var assets []asset
	for _, name := range []string{"Orchard.exe", "Orchard-1.0.8-amd64.msix", "../Orchard-1.0.8-universal.dmg", "orchard_1.0.8-x_amd64.deb", "Orchard-1.0.7-universal.dmg"} {
		assets = append(assets, fixture(name, "wrong"))
	}
	for _, name := range cases {
		assets = append(assets, fixture(name, "correct"))
	}
	for platform, want := range cases {
		if a := selectAsset(assets, "v1.0.8", platform); a.Name != want {
			t.Errorf("platform %v: got %q, want %q", platform, a.Name, want)
		}
	}
	if a := selectAsset(assets, "v1.0.8", target{"deb", "386"}); a.Name != "" {
		t.Fatal("unsupported platform accepted")
	}
}

func TestPackageMetadataRequired(t *testing.T) {
	good := fixture("Orchard-1.0.8-universal.dmg", "content")
	for _, change := range []func(*asset){
		func(a *asset) { a.State = "new" }, func(a *asset) { a.Digest = "" }, func(a *asset) { a.Digest = "sha256:" + strings.Repeat("z", 64) },
		func(a *asset) { a.Size = 0 }, func(a *asset) { a.Size = 1 << 30 },
	} {
		a := good
		change(&a)
		if got := selectAsset([]asset{a}, "1.0.8", target{"dmg", "arm64"}); got.Name != "" {
			t.Fatalf("accepted %+v", got)
		}
	}
}

func TestPendingInstaller(t *testing.T) {
	p := target{"dmg", "arm64"}
	if !releaseFor("v1.0.8", nil, p).Pending {
		t.Fatal("missing installer should be retried")
	}
	if releaseFor("v1.0.8", []asset{fixture("Orchard-1.0.8-universal.dmg", "ok")}, p).Pending {
		t.Fatal("finished package still pending")
	}
	if r := releaseFor("v1.0.8", nil, target{"store", "arm64"}); r.Pending || !r.Store {
		t.Fatal("Store updates should stay in Store")
	}
}
