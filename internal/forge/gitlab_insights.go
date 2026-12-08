package forge

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// gitlabProjectInfo is the part of GitLab's project object insights use.
type gitlabProjectInfo struct {
	Description    string    `json:"description"`
	WebURL         string    `json:"web_url"`
	DefaultBranch  string    `json:"default_branch"`
	Topics         []string  `json:"topics"`
	Stars          int       `json:"star_count"`
	Forks          int       `json:"forks_count"`
	OpenIssues     int       `json:"open_issues_count"`
	Visibility     string    `json:"visibility"`
	Archived       bool      `json:"archived"`
	CreatedAt      time.Time `json:"created_at"`
	LastActivityAt time.Time `json:"last_activity_at"`
	ForkedFrom     *struct{} `json:"forked_from_project"`
	License        *struct {
		Nickname string `json:"nickname"`
		Name     string `json:"name"`
	} `json:"license"`
	Statistics *struct {
		Commits        int   `json:"commit_count"`
		RepositorySize int64 `json:"repository_size"`
	} `json:"statistics"`
}

// gitlabFetches is a month of git fetches and clones.
type gitlabFetches struct {
	Fetches struct {
		Total int `json:"total"`
		Days  []struct {
			Count int    `json:"count"`
			Date  string `json:"date"`
		} `json:"days"`
	} `json:"fetches"`
}

// fetchNote explains missing fetch counts.
const fetchNote = "Fetch and clone counts are only shown to members with at least the Reporter role."

// Insights gathers GitLab's statistics for a project. GitLab counts git
// fetches (clones included) for the last month, but not page views or
// release downloads.
func (c *gitlabClient) Insights(ctx context.Context, repo string) (Insights, error) {
	var (
		in      Insights
		info    gitlabProjectInfo
		infoErr error
		wg      sync.WaitGroup
	)
	project := c.project(repo)
	wg.Go(func() { _, infoErr = c.http.get(ctx, project+"?statistics=true&license=true", &info) })
	wg.Go(func() { in.Overview.OpenPulls, in.Overview.HasPulls = c.openMergeRequests(ctx, project) })
	wg.Go(func() {
		var langs map[string]float64
		if _, err := c.http.get(ctx, project+"/languages", &langs); err == nil {
			in.Languages = sharesOf(langs)
		}
	})
	wg.Go(func() {
		var list []struct {
			Name    string `json:"name"`
			Commits int    `json:"commits"`
		}
		if _, err := c.http.get(ctx, project+"/repository/contributors?order_by=commits&sort=desc&per_page=12", &list); err == nil {
			for _, p := range list {
				in.Contributors = append(in.Contributors, Contributor{Name: p.Name, Commits: p.Commits})
			}
		}
	})
	var fetchErr error
	wg.Go(func() { in.Traffic, fetchErr = c.fetches(ctx, project) })
	wg.Wait()
	if infoErr != nil {
		return Insights{}, infoErr
	}
	if errors.Is(fetchErr, errNoTrafficAccess) {
		in.Notes = append(in.Notes, fetchNote)
	}
	in.Overview = info.overview(in.Overview)
	return in, nil
}

func (p gitlabProjectInfo) overview(o Overview) Overview {
	o.Description, o.WebURL, o.DefaultBranch, o.Topics = p.Description, p.WebURL, p.DefaultBranch, p.Topics
	o.Stars, o.Forks, o.OpenIssues = p.Stars, p.Forks, p.OpenIssues
	o.Private, o.Archived, o.Fork = p.Visibility != "public", p.Archived, p.ForkedFrom != nil
	o.Created, o.Pushed = p.CreatedAt, p.LastActivityAt
	if p.License != nil {
		o.License = p.License.Nickname
		if o.License == "" {
			o.License = p.License.Name
		}
	}
	if p.Statistics != nil {
		o.Commits, o.HasCommits, o.SizeKB = p.Statistics.Commits, true, p.Statistics.RepositorySize/1024
	}
	return o
}

// openMergeRequests reads the open merge request count from the
// pagination total of a one-item page.
func (c *gitlabClient) openMergeRequests(ctx context.Context, project string) (int, bool) {
	var one []struct{}
	resp, err := c.http.get(ctx, project+"/merge_requests?state=opened&per_page=1", &one)
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(resp.Header.Get("X-Total"))
	return n, err == nil
}

func (c *gitlabClient) fetches(ctx context.Context, project string) (*Traffic, error) {
	var f gitlabFetches
	resp, err := c.http.get(ctx, project+"/statistics", &f)
	if err != nil {
		if resp != nil && (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusNotFound) {
			return nil, errNoTrafficAccess
		}
		return nil, err
	}
	t := &Traffic{ClonesTotal: f.Fetches.Total}
	for _, d := range f.Fetches.Days {
		day, err := time.Parse(time.DateOnly, d.Date)
		if err != nil {
			continue
		}
		t.Clones = append(t.Clones, DayCount{Day: day, Count: d.Count})
	}
	// GitLab lists the newest day first.
	for i, j := 0, len(t.Clones)-1; i < j; i, j = i+1, j-1 {
		t.Clones[i], t.Clones[j] = t.Clones[j], t.Clones[i]
	}
	return t, nil
}
