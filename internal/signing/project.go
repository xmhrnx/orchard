package signing

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"orchard/internal/coffer"
	"orchard/internal/gitx"
)

// Project snapshots the real fetch remote and the Giode bundle ID separately.
func Project(ctx context.Context, dir string) (coffer.Project, error) {
	c, err := config(dir)
	if err != nil {
		return coffer.Project{}, err
	}
	repo, _ := coffer.Repository(gitx.OriginURL(ctx, dir))
	if err := ctx.Err(); err != nil {
		return coffer.Project{}, err
	}
	if repo == "" && c.App.ID == "" {
		return coffer.Project{}, errors.New("the checkout has neither a matchable Git remote nor a Giode bundle ID")
	}
	return coffer.Project{Repository: repo, BundleID: c.App.ID}, nil
}

func projectKey(p coffer.Project) string { return p.Repository + "\n" + p.BundleID }

func recheck(ctx context.Context, dir string, expected coffer.Project) error {
	p, err := Project(ctx, dir)
	if err != nil {
		return err
	}
	if p != expected {
		return errors.New("the Git remote or bundle ID changed; reopen the signing action")
	}
	return nil
}

// discover prefers the Git link. A bundle ID disambiguates a shared remote
// or lets Coffer find an unlinked app. It never overrides a conflicting link.
func discover(ctx context.Context, src Source, p coffer.Project) (coffer.Project, coffer.Metadata, error) {
	if p.Repository == "" || p.BundleID == "" {
		m, err := src.Lookup(ctx, p)
		return p, m, err
	}
	remoteOnly := coffer.Project{Repository: p.Repository}
	m, err := src.Lookup(ctx, remoteOnly)
	switch {
	case err == nil && m.BundleID == "":
		return remoteOnly, m, nil
	case err == nil && m.BundleID != p.BundleID:
		return p, coffer.Metadata{}, errors.New("the linked Coffer app's bundle ID does not match this project")
	case err == nil:
		return p, m, nil
	case errors.Is(err, coffer.ErrNoApp) || errors.Is(err, coffer.ErrAmbiguous):
		m, err = src.Lookup(ctx, p)
		return p, m, err
	default:
		return p, coffer.Metadata{}, err
	}
}

func mapping(m coffer.Metadata, names ...string) string {
	for _, n := range names {
		if slices.Contains(m.Names, n) {
			return n
		}
	}
	return ""
}

// pick prefers the app's own assets over Globals. It never picks arbitrarily
// among multiple candidates at the same priority.
func pick(m coffer.Metadata, label string, eligible func(coffer.AssetSummary) bool) (coffer.AssetSummary, error) {
	var local, shared []coffer.AssetSummary
	for _, a := range m.Assets {
		if a.ID == "" || !eligible(a) || (!a.Expires.IsZero() && !a.Expires.After(time.Now())) {
			continue
		}
		if a.Shared {
			shared = append(shared, a)
		} else {
			local = append(local, a)
		}
	}
	if len(local) == 0 {
		local = shared
	}
	switch len(local) {
	case 0:
		return coffer.AssetSummary{}, nil
	case 1:
		return local[0], nil
	default:
		return coffer.AssetSummary{}, fmt.Errorf("multiple %s match in Coffer; Orchard will not guess which one to use", label)
	}
}

func description(a coffer.AssetSummary) string {
	return strings.ToLower(a.Name + " " + a.Filename + " " + a.Detail)
}

type item struct {
	asset coffer.AssetSummary
	name  string
}

func (i item) add(names, assets *[]string) {
	if i.asset.ID != "" {
		*assets = append(*assets, i.asset.ID)
	}
	if i.name != "" {
		*names = append(*names, i.name)
	}
}

func (i item) data(b coffer.Bundle) ([]byte, error) {
	if i.asset.ID != "" {
		a := b.Assets[i.asset.ID]
		if a.Kind != i.asset.Kind || len(a.Data) == 0 {
			return nil, errors.New("Coffer returned a missing or unexpected signing file")
		}
		return a.Data, nil
	}
	return decodeMapping(b.Values[i.name])
}

// LocalPassword returns the password for the explicitly requested local backup.
func LocalPassword(src Source, p coffer.Project) (string, error) {
	return src.LocalPassword(projectKey(p))
}
