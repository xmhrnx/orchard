package forge

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

// PagesSite describes a GitHub Pages site and its latest publish attempt.
// Site settings and deployments have separate read permissions.
type PagesSite struct {
	URL, Domain, Status     string
	HTTPS                   *bool
	Workflow                bool
	Branch, Path            string
	Commit, Result, Message string
	Updated                 time.Time
}

func (c *githubClient) pages(ctx context.Context, base string) *PagesSite {
	var site struct {
		URL       string                        `json:"html_url"`
		Domain    string                        `json:"cname"`
		Status    string                        `json:"status"`
		HTTPS     *bool                         `json:"https_enforced"`
		BuildType string                        `json:"build_type"`
		Source    struct{ Branch, Path string } `json:"source"`
	}
	_, err := c.http.get(ctx, base+"/pages", &site)
	p := &PagesSite{}
	if err == nil {
		p.URL, p.Domain, p.Status, p.HTTPS = siteURL(site.URL), site.Domain, site.Status, site.HTTPS
		p.Workflow = site.BuildType == "workflow"
		if !p.Workflow {
			p.Branch, p.Path = site.Source.Branch, site.Source.Path
			var build struct {
				Status, Commit string
				Updated        time.Time `json:"updated_at"`
				Error          struct{ Message string }
			}
			if _, err := c.http.get(ctx, base+"/pages/builds/latest", &build); err == nil {
				p.Result, p.Commit, p.Updated, p.Message = build.Status, build.Commit, build.Updated, build.Error.Message
				return p
			}
		}
	}

	// Actions publishes to the github-pages environment. Never follow a
	// response URL with the account token or make requests to the website.
	var deployments []struct {
		ID      int64
		SHA     string
		Created time.Time `json:"created_at"`
	}
	if _, err := c.http.get(ctx, base+"/deployments?environment=github-pages&per_page=1", &deployments); err != nil || len(deployments) == 0 {
		return p
	}
	d := deployments[0]
	p.Commit, p.Updated = d.SHA, d.Created
	var statuses []struct {
		State, Description string
		URL                string    `json:"environment_url"`
		Updated            time.Time `json:"updated_at"`
	}
	endpoint := fmt.Sprintf("%s/deployments/%d/statuses?per_page=1", base, d.ID)
	if _, err := c.http.get(ctx, endpoint, &statuses); err == nil && len(statuses) > 0 {
		s := statuses[0]
		p.Result, p.Message = s.State, s.Description
		if !s.Updated.IsZero() {
			p.Updated = s.Updated
		}
		if p.URL == "" {
			p.URL = siteURL(s.URL)
		}
	}
	return p
}

func siteURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	return raw
}
