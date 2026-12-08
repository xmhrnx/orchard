package forge

import "testing"

func TestRepoPath(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"owner/name", "owner/name", true},
		{"group/sub/name", "group/sub/name", true},
		{"o/my repo", "o/my%20repo", true},
		{"o/a?b#c", "o/a%3Fb%23c", true},
		{"o/50%", "o/50%25", true},
		{"", "", false},
		{"/o/r", "", false},
		{"o/r/", "", false},
		{"o//r", "", false},
		{"o/./r", "", false},
		{"o/../../user", "", false},
		{"..", "", false},
	}
	for _, c := range cases {
		got, err := repoPath(c.in)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("repoPath(%q) = %q, %v; want %q, ok %v", c.in, got, err, c.want, c.ok)
		}
	}
}

func TestAPIBase(t *testing.T) {
	cases := []struct {
		host, want string
		ok         bool
	}{
		{"gitlab.com", "https://gitlab.com/api/v4", true},
		{"git.example.com:8443", "https://git.example.com:8443/api/v4", true},
		{"example.com/gitlab/", "https://example.com/gitlab/api/v4", true},
		{"", "", false},
		{"user:pass@gitlab.com", "", false},
		{"evil.com@gitlab.com", "", false},
		{"gitlab.com?x=1", "", false},
		{"gitlab.com?", "", false},
		{"gitlab.com#frag", "", false},
		{"https://gitlab.com/", "https://gitlab.com/api/v4", true},
		{"http://gitlab.com", "", false},
	}
	for _, c := range cases {
		got, err := apiBase(c.host, "/api/v4")
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("apiBase(%q) = %q, %v; want %q, ok %v", c.host, got, err, c.want, c.ok)
		}
	}
}

func TestNewRejectsBadHosts(t *testing.T) {
	for _, k := range []Kind{GitHub, GitLab, Gitea} {
		if _, err := New(Account{Kind: k, Host: "tok@evil.example"}, "t"); err == nil {
			t.Errorf("%s: a host with credentials was accepted", k)
		}
	}
}

func TestSameEndpoint(t *testing.T) {
	const base = "https://api.bitbucket.org/2.0"
	cases := []struct {
		next string
		want bool
	}{
		{"https://api.bitbucket.org/2.0/repositories?page=2", true},
		{"https://API.bitbucket.org/2.0/repositories/o/r/pullrequests?page=3", true},
		{"http://api.bitbucket.org/2.0/repositories?page=2", false},
		{"https://evil.example/2.0/repositories?page=2", false},
		{"https://api.bitbucket.org.evil.example/2.0/x", false},
		{"https://u:p@api.bitbucket.org/2.0/x", false},
		{"https://api.bitbucket.org/2.0x/repositories", false},
		{"https://api.bitbucket.org/1.0/repositories", false},
		{"https://api.bitbucket.org/2.0/../internal", false},
		{"/2.0/repositories?page=2", false},
		{"::", false},
	}
	for _, c := range cases {
		if got := sameEndpoint(base, c.next); got != c.want {
			t.Errorf("sameEndpoint(%q) = %v, want %v", c.next, got, c.want)
		}
	}
}
