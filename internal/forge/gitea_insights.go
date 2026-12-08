package forge

import (
	"context"
	"sync"
	"time"
)

// giteaRepoInfo is the part of Gitea's repository object insights use.
type giteaRepoInfo struct {
	Description   string    `json:"description"`
	Website       string    `json:"website"`
	HTMLURL       string    `json:"html_url"`
	DefaultBranch string    `json:"default_branch"`
	Topics        []string  `json:"topics"`
	Stars         int       `json:"stars_count"`
	Forks         int       `json:"forks_count"`
	Watchers      int       `json:"watchers_count"`
	OpenIssues    int       `json:"open_issues_count"`
	OpenPulls     int       `json:"open_pr_counter"`
	Size          int64     `json:"size"`
	Private       bool      `json:"private"`
	Archived      bool      `json:"archived"`
	Fork          bool      `json:"fork"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Insights gathers what Gitea and Forgejo report: the repository's
// numbers, its languages and its release downloads.
func (c *giteaClient) Insights(ctx context.Context, repo string) (Insights, error) {
	var (
		in      Insights
		info    giteaRepoInfo
		infoErr error
		wg      sync.WaitGroup
	)
	base, err := c.repoURL(repo)
	if err != nil {
		return Insights{}, err
	}
	wg.Go(func() { _, infoErr = c.http.get(ctx, base, &info) })
	wg.Go(func() {
		var langs map[string]float64
		if _, err := c.http.get(ctx, base+"/languages", &langs); err == nil {
			in.Languages = sharesOf(langs)
		}
	})
	wg.Go(func() {
		if releases, err := c.Releases(ctx, repo); err == nil {
			in.Downloads = downloadsOf(releases, true)
		}
	})
	wg.Wait()
	if infoErr != nil {
		return Insights{}, infoErr
	}
	in.Overview = Overview{
		Description: info.Description, Homepage: info.Website, WebURL: info.HTMLURL, DefaultBranch: info.DefaultBranch,
		Topics: info.Topics, Stars: info.Stars, Forks: info.Forks, Watchers: info.Watchers, HasWatchers: true,
		OpenIssues: info.OpenIssues, OpenPulls: info.OpenPulls, HasPulls: true, SizeKB: info.Size,
		Private: info.Private, Archived: info.Archived, Fork: info.Fork, Created: info.CreatedAt, Pushed: info.UpdatedAt,
	}
	return in, nil
}
