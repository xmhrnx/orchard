package signing

import (
	"context"
	"errors"
	"net/mail"
	"os"
	"strings"

	"orchard/internal/coffer"
)

// API keys are preferred. A complete Apple ID/app-specific password setup
// works too, with one ephemeral keychain profile for the whole build.
type notaryPlan struct {
	api                   item
	login, password, team item
}

func notaryCredentials(m coffer.Metadata) (notaryPlan, error) {
	if n := mapping(m, NotaryKey); n != "" {
		return notaryPlan{api: item{name: n}}, nil
	}
	a, err := pick(m, "App Store Connect API keys", func(a coffer.AssetSummary) bool { return a.Kind == "apikey" })
	if err != nil {
		return notaryPlan{}, err
	}
	if a.ID != "" {
		return notaryPlan{api: item{asset: a}}, nil
	}
	login, err := notaryText(m, "Apple IDs", "GIODE_NOTARY_ID", "APPLE_ID", "APPLE_NOTARY_ID", "MACOS_NOTARY_ID", "NOTARY_APPLE_ID")
	if err != nil {
		return notaryPlan{}, err
	}
	pass, err := notaryText(m, "app-specific passwords", "GIODE_NOTARY_PASS", "APPLE_APP_SPECIFIC_PASSWORD", "APP_SPECIFIC_PASSWORD", "APPLE_ID_PASSWORD", "NOTARY_PASSWORD", "NOTARY_PASS")
	if err != nil {
		return notaryPlan{}, err
	}
	team, err := notaryText(m, "Apple team IDs", "GIODE_NOTARY_TEAM_ID", "APPLE_TEAM_ID", "NOTARY_TEAM_ID")
	if err != nil {
		return notaryPlan{}, err
	}
	if !present(login) || !present(pass) {
		return notaryPlan{}, errors.New("no notarization credentials matched in Coffer: use an App Store Connect team API key or GIODE_NOTARY_ID and GIODE_NOTARY_PASS (an Apple app-specific password)")
	}
	return notaryPlan{login: login, password: pass, team: team}, nil
}

func present(i item) bool { return i.name != "" || i.asset.ID != "" }

func notaryText(m coffer.Metadata, label string, names ...string) (item, error) {
	if n := mapping(m, names...); n != "" {
		return item{name: n}, nil
	}
	normalize := func(s string) string {
		return strings.Join(strings.FieldsFunc(strings.ToUpper(s), func(r rune) bool {
			return !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
		}), "_")
	}
	a, err := pick(m, label, func(a coffer.AssetSummary) bool {
		if a.Kind != "secret" {
			return false
		}
		for _, name := range names {
			if normalize(a.Name) == name {
				return true
			}
		}
		return false
	})
	return item{asset: a}, err
}

func textInput(b coffer.Bundle, i item) string {
	if i.name != "" {
		return b.Values[i.name]
	}
	a := b.Assets[i.asset.ID]
	if a.Kind == "secret" {
		return a.Password
	}
	return ""
}

type privatePromptExecutor interface {
	RunWithPassword(label, bin string, args []string, password string) error
}

func prepareNotary(ctx context.Context, x Executor, src Source, p coffer.Project, m coffer.Metadata, plan notaryPlan, k signingKeychain, tmp, target string) (args []string, cleanup func(), err error) {
	if present(plan.api) {
		key, keyID, issuer, err := notaryKey(ctx, src, p, m, plan.api, tmp, target)
		if err != nil {
			return nil, nil, err
		}
		return []string{"--key", key, "--key-id", keyID, "--issuer", issuer}, func() { _ = os.Remove(key) }, nil
	}
	var names, assets []string
	plan.login.add(&names, &assets)
	plan.password.add(&names, &assets)
	plan.team.add(&names, &assets)
	b, err := src.Fetch(ctx, p, names, assets)
	if err != nil {
		return nil, nil, err
	}
	defer b.Clear()
	login := strings.TrimSpace(textInput(b, plan.login))
	pass := strings.TrimSpace(textInput(b, plan.password))
	team := strings.TrimSpace(textInput(b, plan.team))
	if !present(plan.team) {
		team = m.TeamID
		if team == "" {
			team = k.team
		}
	}
	email, mailErr := mail.ParseAddress(login)
	if mailErr != nil || email.Address != login || !apiID.MatchString(team) || !appPassword(pass) {
		return nil, nil, errors.New("Coffer needs a valid Apple ID email, app-specific password, and 10-character Apple team ID for notarization")
	}
	prompt, ok := x.(privatePromptExecutor)
	if !ok {
		return nil, nil, errors.New("private Apple notarization prompts are unavailable")
	}
	const profile = "orchard-notary"
	// k.path belongs to this build only. Its normal cleanup removes the
	// stored credentials along with the signing identity.
	err = prompt.RunWithPassword("Preparing Apple ID notarization credentials", "/usr/bin/xcrun",
		[]string{
			"notarytool", "store-credentials", profile, "--apple-id", login, "--team-id", team,
			"--keychain", k.path, "--no-validate",
		}, pass)
	if err != nil {
		return nil, nil, err
	}
	return []string{"--keychain-profile", profile, "--keychain", k.path}, func() {}, nil
}

// Limit input to printable characters without terminal control or whitespace.
func appPassword(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	for _, r := range s {
		if r < '!' || r > '~' {
			return false
		}
	}
	return true
}
