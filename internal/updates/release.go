// Package updates checks Orchard's public GitHub releases without using
// any of the user's connected accounts or repository credentials.
package updates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/mod/semver"
)

const endpoint = "https://api.github.com/repos/xmhrnx/orchard/releases/latest"

// Release preserves the exact tag for the link, including its optional v.
type Release struct {
	Tag     string
	asset   asset
	Pending bool // CI has not uploaded a verified package for this platform yet.
	Store   bool // Microsoft Store manages this installation.
}

func version(tag string) string {
	if !strings.HasPrefix(tag, "v") {
		return "v" + tag
	}
	return tag
}

// Known reports whether the build has a comparable version. Plain Go
// development builds don't have a version embedded by the Giode CLI.
func Known(current string) bool { return semver.IsValid(version(current)) }

func (r Release) NewerThan(current string) bool {
	return Known(current) && semver.Compare(version(r.Tag), version(current)) > 0
}

// URL always points at Orchard, independent of URLs in the API response.
func (r Release) URL() string {
	return "https://github.com/xmhrnx/orchard/releases/tag/" + r.Tag
}

func latest(ctx context.Context) (Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Orchard")
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return Release{}, errors.New("Couldn’t reach GitHub. Check your connection and try again.")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return Release{}, errors.New("No published Orchard release was found.")
	case http.StatusForbidden, http.StatusTooManyRequests:
		return Release{}, errors.New("GitHub declined the update check. Try again later.")
	default:
		return Release{}, fmt.Errorf("GitHub returned HTTP %d. Try again later.", resp.StatusCode)
	}
	return readRelease(resp.Body)
}

func readRelease(body io.Reader) (Release, error) {
	var data struct {
		Assets     []asset `json:"assets"`
		Tag        string  `json:"tag_name"`
		Draft      bool    `json:"draft"`
		Prerelease bool    `json:"prerelease"`
	}
	const maxSize = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(body, maxSize+1))
	if err != nil || len(raw) > maxSize || json.Unmarshal(raw, &data) != nil || data.Draft || data.Prerelease ||
		!Known(data.Tag) || semver.Prerelease(version(data.Tag)) != "" {
		return Release{}, errors.New("GitHub didn’t return a valid stable release.")
	}
	return releaseFor(data.Tag, data.Assets, platform()), nil
}

func releaseFor(tag string, assets []asset, t target) Release {
	a := selectAsset(assets, tag, t)
	store := t.kind == "store"
	return Release{Tag: tag, asset: a, Store: store, Pending: !store && t.kind != "" && a.Name == ""}
}
