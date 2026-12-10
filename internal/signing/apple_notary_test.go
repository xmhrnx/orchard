package signing

import (
	"context"
	"slices"
	"strings"
	"testing"

	"orchard/internal/coffer"
)

type promptTestExecutor struct {
	Executor
	prompt func(string, string, []string, string) error
}

func (x promptTestExecutor) RunWithPassword(label, bin string, args []string, password string) error {
	return x.prompt(label, bin, args, password)
}

func TestNotaryUsesCofferAppleIDWithoutPasswordInArguments(t *testing.T) {
	m := coffer.Metadata{Names: []string{"GIODE_NOTARY_ID", "GIODE_NOTARY_PASS"}}
	plan, err := notaryCredentials(m)
	if err != nil {
		t.Fatal(err)
	}
	const password = "mock-app-specific-pass"
	const login = "orchard@example.com"
	const team = "TEAMABC123"
	p := coffer.Project{BundleID: "com.example.app"}
	s := &fakeSource{fetch: func(got coffer.Project, names, assets []string) (coffer.Bundle, error) {
		if got != p || !slices.Equal(names, m.Names) || len(assets) != 0 {
			t.Fatal("wrong Coffer inputs requested")
		}
		return coffer.Bundle{Values: map[string]string{m.Names[0]: login, m.Names[1]: password}}, nil
	}}
	const keychain = "private-build.keychain-db"
	prompted := false
	x := promptTestExecutor{prompt: func(_ string, bin string, args []string, input string) error {
		prompted = true
		want := []string{"notarytool", "store-credentials", "orchard-notary", "--apple-id", login, "--team-id", team, "--keychain", keychain, "--no-validate"}
		if bin != "/usr/bin/xcrun" || !slices.Equal(args, want) || input != password {
			t.Fatal("password not limited to secure prompt")
		}
		return nil
	}}
	args, cleanup, err := prepareNotary(context.Background(), x, s, p, m, plan, signingKeychain{path: keychain, team: team}, t.TempDir(), "macos")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if !prompted || !slices.Equal(args, []string{"--keychain-profile", "orchard-notary", "--keychain", keychain}) {
		t.Fatal("submission did not use the temporary credential profile")
	}
}

func TestNotaryDiscoversNativeCofferPasswordAndPrefersAPIKey(t *testing.T) {
	m := coffer.Metadata{Assets: []coffer.AssetSummary{
		{ID: "email", Name: "Apple ID", Kind: "secret"},
		{ID: "password", Name: "Apple App-Specific Password", Kind: "secret", Shared: true},
	}}
	p, err := notaryCredentials(m)
	if err != nil || p.login.asset.ID != "email" || p.password.asset.ID != "password" {
		t.Fatal("native password items not selected", err)
	}
	m.Assets = append(m.Assets, coffer.AssetSummary{ID: "api", Kind: "apikey"})
	p, err = notaryCredentials(m)
	if err != nil || p.api.asset.ID != "api" || present(p.password) {
		t.Fatal("API key not preferred", err)
	}
	if _, err := notaryCredentials(coffer.Metadata{Names: []string{"GIODE_NOTARY_ID"}}); err == nil || !strings.Contains(err.Error(), "GIODE_NOTARY_PASS") {
		t.Fatal("missing-password diagnosis is not actionable")
	}
	if appPassword("no\nsecond-line") || appPassword("escaped\x1b") {
		t.Fatal("terminal control characters accepted")
	}
}
