package forge

import (
	"context"
	"slices"
	"sync"
	"time"
)

// bitbucketRepoInfo is the part of Bitbucket's repository object
// insights use.
type bitbucketRepoInfo struct {
	Description string    `json:"description"`
	Website     string    `json:"website"`
	Language    string    `json:"language"`
	Size        int64     `json:"size"`
	Private     bool      `json:"is_private"`
	CreatedOn   time.Time `json:"created_on"`
	UpdatedOn   time.Time `json:"updated_on"`
	Parent      *struct{} `json:"parent"`
	MainBranch  *struct {
		Name string `json:"name"`
	} `json:"mainbranch"`
	Links struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"links"`
}

// Insights gathers what Bitbucket reports: the repository's facts,
// watcher, fork and pull request counts, and how often each file in its
// Downloads section was fetched.
func (c *bitbucketClient) Insights(ctx context.Context, repo string) (Insights, error) {
	var (
		in      Insights
		info    bitbucketRepoInfo
		infoErr error
		wg      sync.WaitGroup
	)
	base, err := c.repoURL(repo)
	if err != nil {
		return Insights{}, err
	}
	count := func(path string) (int, bool) {
		var page struct {
			Size *int `json:"size"`
		}
		if _, err := c.http.get(ctx, base+path, &page); err != nil || page.Size == nil {
			return 0, false
		}
		return *page.Size, true
	}
	wg.Go(func() { _, infoErr = c.http.get(ctx, base, &info) })
	wg.Go(func() { in.Overview.Watchers, in.Overview.HasWatchers = count("/watchers?pagelen=1") })
	wg.Go(func() { in.Overview.Forks, _ = count("/forks?pagelen=1") })
	wg.Go(func() { in.Overview.OpenPulls, in.Overview.HasPulls = count("/pullrequests?state=OPEN&pagelen=1") })
	wg.Go(func() { in.Downloads = c.downloads(ctx, base) })
	wg.Wait()
	if infoErr != nil {
		return Insights{}, infoErr
	}
	o := &in.Overview
	o.Description, o.Homepage, o.WebURL = info.Description, info.Website, info.Links.HTML.Href
	o.SizeKB, o.Private, o.Fork, o.Created, o.Pushed = info.Size/1024, info.Private, info.Parent != nil, info.CreatedOn, info.UpdatedOn
	if info.MainBranch != nil {
		o.DefaultBranch = info.MainBranch.Name
	}
	if info.Language != "" {
		in.Languages = []Language{{Name: info.Language, Share: 1}}
	}
	return in, nil
}

// downloads counts the files of the repository's Downloads section.
func (c *bitbucketClient) downloads(ctx context.Context, base string) Downloads {
	var page struct {
		Values []struct {
			Name      string `json:"name"`
			Downloads int    `json:"downloads"`
		} `json:"values"`
	}
	if _, err := c.http.get(ctx, base+"/downloads?pagelen=100", &page); err != nil {
		return Downloads{}
	}
	d := Downloads{Counted: len(page.Values) > 0}
	for _, f := range page.Values {
		d.Total += f.Downloads
		d.Releases = append(d.Releases, ReleaseDownloads{Name: f.Name, Total: f.Downloads})
	}
	slices.SortStableFunc(d.Releases, func(a, b ReleaseDownloads) int { return b.Total - a.Total })
	return d
}
