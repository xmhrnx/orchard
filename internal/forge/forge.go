// Package forge talks to git hosting services (GitHub, GitLab, Gitea and
// Forgejo, Bitbucket) for what plain git can't do: listing an account's
// repositories and working with pull and merge requests.
package forge

import (
	"context"
	"fmt"
	"time"
)

// Kind is a hosting service's API family.
type Kind string

// Supported services. Gitea also covers Forgejo and Codeberg.
const (
	GitHub    Kind = "github"
	GitLab    Kind = "gitlab"
	Gitea     Kind = "gitea"
	Bitbucket Kind = "bitbucket"
)

// Kinds lists the services in the order the UI offers them.
var Kinds = []Kind{GitHub, GitLab, Gitea, Bitbucket}

// Account identifies a login. Its credential stays in the CLI or system vault.
type Account struct {
	ID       string `json:"id"`
	Kind     Kind   `json:"kind"`
	Host     string `json:"host"`
	Username string `json:"username"`
	UseCLI   bool   `json:"use_cli,omitempty"`
}

// RemoteRepo is a repository the account can see.
type RemoteRepo struct {
	FullName      string
	Description   string
	CloneHTTPS    string
	CloneSSH      string
	WebURL        string
	DefaultBranch string
	Private       bool
	Fork          bool
	Stars         int
	Updated       time.Time
}

// PullRequest is an open pull request (merge request on GitLab).
type PullRequest struct {
	Number  int
	Title   string
	Author  string
	Source  string
	Target  string
	Draft   bool
	Updated time.Time
	WebURL  string
}

// Client is the API of one service for one account.
type Client interface {
	// CurrentUser returns the login the token belongs to.
	CurrentUser(ctx context.Context) (string, error)
	// Repositories lists repositories the user owns or belongs to.
	Repositories(ctx context.Context) ([]RemoteRepo, error)
	// PullRequests lists open pull requests of a repository ("owner/name").
	PullRequests(ctx context.Context, repo string) ([]PullRequest, error)
	// ClosePullRequest closes (declines) a pull request without merging.
	ClosePullRequest(ctx context.Context, repo string, number int) error
	// MergePullRequest merges a pull request.
	MergePullRequest(ctx context.Context, repo string, number int) error
}

// Compile-time checks that each client offers what its service has.
var (
	_ Client         = (*githubClient)(nil)
	_ Client         = (*gitlabClient)(nil)
	_ Client         = (*giteaClient)(nil)
	_ Client         = (*bitbucketClient)(nil)
	_ Releases       = (*githubClient)(nil)
	_ Releases       = (*gitlabClient)(nil)
	_ Releases       = (*giteaClient)(nil)
	_ Workflows      = (*githubClient)(nil)
	_ Workflows      = (*gitlabClient)(nil)
	_ Workflows      = (*bitbucketClient)(nil)
	_ InsightsSource = (*githubClient)(nil)
	_ InsightsSource = (*gitlabClient)(nil)
	_ InsightsSource = (*giteaClient)(nil)
	_ InsightsSource = (*bitbucketClient)(nil)
)

// New returns the client for an account. The account's host must be a
// plain host name (with an optional port or path), never a URL with
// credentials, a query or a fragment.
func New(a Account, token string) (Client, error) {
	h := newHTTP(token)
	switch a.Kind {
	case GitHub:
		base, err := githubAPI(a.Host)
		if err != nil {
			return nil, err
		}
		return &githubClient{http: h, base: base}, nil
	case GitLab:
		base, err := apiBase(a.Host, "/api/v4")
		if err != nil {
			return nil, err
		}
		return &gitlabClient{http: h, base: base}, nil
	case Gitea:
		base, err := apiBase(a.Host, "/api/v1")
		if err != nil {
			return nil, err
		}
		return &giteaClient{http: h, base: base}, nil
	case Bitbucket:
		return &bitbucketClient{http: h.withBasic(a.Username), base: "https://api.bitbucket.org/2.0"}, nil
	}
	return nil, fmt.Errorf("unsupported service %q", a.Kind)
}

// DefaultHost is the public host of a service, prefilled when adding one.
func DefaultHost(k Kind) string {
	switch k {
	case GitHub:
		return "github.com"
	case GitLab:
		return "gitlab.com"
	case Gitea:
		return "codeberg.org"
	case Bitbucket:
		return "bitbucket.org"
	}
	return ""
}

// Title is the service's display name.
func (k Kind) Title() string {
	switch k {
	case GitHub:
		return "GitHub"
	case GitLab:
		return "GitLab"
	case Gitea:
		return "Gitea / Forgejo"
	case Bitbucket:
		return "Bitbucket"
	}
	return string(k)
}

// GitUser is the user name to pair with the token for HTTPS git access.
func (a Account) GitUser() string {
	switch a.Kind {
	case GitHub:
		return "x-access-token"
	case GitLab:
		return "oauth2"
	default:
		return a.Username
	}
}

// TokenKey is the secure-store entry holding the account's token.
func (a Account) TokenKey() string { return "token:" + a.ID }

// githubAPI is the API root for github.com or a GitHub Enterprise host.
func githubAPI(host string) (string, error) {
	if host == "" || host == "github.com" {
		return "https://api.github.com", nil
	}
	return apiBase(host, "/api/v3")
}
