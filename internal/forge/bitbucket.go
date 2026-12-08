package forge

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// bitbucketClient speaks Bitbucket Cloud's 2.0 API with an app password.
type bitbucketClient struct {
	http *httpClient
	base string
}

type bitbucketLink struct {
	Href string `json:"href"`
	Name string `json:"name"`
}

type bitbucketRepo struct {
	FullName    string    `json:"full_name"`
	Description string    `json:"description"`
	IsPrivate   bool      `json:"is_private"`
	UpdatedOn   time.Time `json:"updated_on"`
	MainBranch  *struct {
		Name string `json:"name"`
	} `json:"mainbranch"`
	Parent *struct{} `json:"parent"`
	Links  struct {
		HTML  bitbucketLink   `json:"html"`
		Clone []bitbucketLink `json:"clone"`
	} `json:"links"`
}

type bitbucketPull struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	UpdatedOn time.Time `json:"updated_on"`
	Author    struct {
		DisplayName string `json:"display_name"`
	} `json:"author"`
	Source struct {
		Branch struct {
			Name string `json:"name"`
		} `json:"branch"`
	} `json:"source"`
	Destination struct {
		Branch struct {
			Name string `json:"name"`
		} `json:"branch"`
	} `json:"destination"`
	Links struct {
		HTML bitbucketLink `json:"html"`
	} `json:"links"`
}

type bitbucketPage[T any] struct {
	Values []T    `json:"values"`
	Next   string `json:"next"`
}

// repoURL is the API URL of a repository.
func (c *bitbucketClient) repoURL(repo string) (string, error) {
	p, err := repoPath(repo)
	if err != nil {
		return "", err
	}
	return c.base + "/repositories/" + p, nil
}

// nextPage is the page link to follow, or "" when there is none or it
// points away from the API (where the credentials mustn't go).
func (c *bitbucketClient) nextPage(next string) string {
	if next == "" || !sameEndpoint(c.base, next) {
		return ""
	}
	return next
}

func (c *bitbucketClient) CurrentUser(ctx context.Context) (string, error) {
	var u struct {
		Username string `json:"username"`
	}
	_, err := c.http.get(ctx, c.base+"/user", &u)
	return u.Username, err
}

func (c *bitbucketClient) Repositories(ctx context.Context) ([]RemoteRepo, error) {
	var all []RemoteRepo
	next := c.base + "/repositories?role=member&pagelen=100&sort=-updated_on"
	for page := 0; next != "" && page < maxPages; page++ {
		var p bitbucketPage[bitbucketRepo]
		if _, err := c.http.get(ctx, next, &p); err != nil {
			return all, err
		}
		for _, r := range p.Values {
			repo := RemoteRepo{
				FullName: r.FullName, Description: r.Description, WebURL: r.Links.HTML.Href,
				Private: r.IsPrivate, Fork: r.Parent != nil, Updated: r.UpdatedOn,
			}
			if r.MainBranch != nil {
				repo.DefaultBranch = r.MainBranch.Name
			}
			for _, l := range r.Links.Clone {
				if l.Name == "ssh" {
					repo.CloneSSH = l.Href
				} else {
					repo.CloneHTTPS = l.Href
				}
			}
			all = append(all, repo)
		}
		next = c.nextPage(p.Next)
	}
	return all, nil
}

func (c *bitbucketClient) PullRequests(ctx context.Context, repo string) ([]PullRequest, error) {
	base, err := c.repoURL(repo)
	if err != nil {
		return nil, err
	}
	var all []PullRequest
	next := base + "/pullrequests?state=OPEN&pagelen=50"
	for page := 0; next != "" && page < maxPages; page++ {
		var p bitbucketPage[bitbucketPull]
		if _, err := c.http.get(ctx, next, &p); err != nil {
			return all, err
		}
		for _, pr := range p.Values {
			all = append(all, PullRequest{
				Number: pr.ID, Title: pr.Title, Author: pr.Author.DisplayName, Source: pr.Source.Branch.Name,
				Target: pr.Destination.Branch.Name, Updated: pr.UpdatedOn, WebURL: pr.Links.HTML.Href,
			})
		}
		next = c.nextPage(p.Next)
	}
	return all, nil
}

func (c *bitbucketClient) ClosePullRequest(ctx context.Context, repo string, number int) error {
	return c.pullAction(ctx, repo, number, "decline")
}

func (c *bitbucketClient) MergePullRequest(ctx context.Context, repo string, number int) error {
	return c.pullAction(ctx, repo, number, "merge")
}

func (c *bitbucketClient) pullAction(ctx context.Context, repo string, number int, action string) error {
	base, err := c.repoURL(repo)
	if err != nil {
		return err
	}
	_, err = c.http.do(ctx, http.MethodPost, fmt.Sprintf("%s/pullrequests/%d/%s", base, number, action), nil, nil)
	return err
}
