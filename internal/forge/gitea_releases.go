package forge

import (
	"context"
	"fmt"
	"net/http"
)

func (c *giteaClient) ReleaseCaps() ReleaseCaps {
	return ReleaseCaps{Drafts: true, Prereleases: true}
}

// Releases pages through a repository's releases until a page comes
// back empty, since servers may cap the page size below the limit asked.
func (c *giteaClient) Releases(ctx context.Context, repo string) ([]Release, error) {
	base, err := c.repoURL(repo)
	if err != nil {
		return nil, err
	}
	var out []Release
	for page := 1; page <= maxPages; page++ {
		var list []githubRelease
		if _, err := c.http.get(ctx, fmt.Sprintf("%s/releases?limit=50&page=%d", base, page), &list); err != nil {
			return nil, err
		}
		if len(list) == 0 {
			break
		}
		for _, r := range list {
			out = append(out, r.release())
		}
	}
	return sortReleases(out), nil
}

func (c *giteaClient) CreateRelease(ctx context.Context, repo string, r NewRelease) (Release, error) {
	base, err := c.repoURL(repo)
	if err != nil {
		return Release{}, err
	}
	body := map[string]any{"tag_name": r.Tag, "name": r.Name, "body": r.Notes, "draft": r.Draft, "prerelease": r.Prerelease}
	if r.Target != "" {
		body["target_commitish"] = r.Target
	}
	var created githubRelease
	resp, err := c.http.do(ctx, http.MethodPost, base+"/releases", body, &created)
	return creationResult(resp, err, created.release())
}

func (c *giteaClient) DeleteRelease(ctx context.Context, repo, id string) error {
	base, err := c.repoURL(repo)
	if err != nil {
		return err
	}
	_, err = c.http.do(ctx, http.MethodDelete, base+"/releases/"+escapeID(id), nil, nil)
	return err
}

func (c *giteaClient) PublishRelease(ctx context.Context, repo, id string) error {
	base, err := c.repoURL(repo)
	if err != nil {
		return err
	}
	_, err = c.http.do(ctx, http.MethodPatch, base+"/releases/"+escapeID(id), map[string]bool{"draft": false}, nil)
	return err
}
