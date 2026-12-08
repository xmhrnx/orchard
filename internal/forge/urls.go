package forge

import (
	"fmt"
	"net/url"
	"strings"
)

// repoPath escapes an "owner/name" (or "group/sub/name") repository path
// for use in an API URL. Empty, "." and ".." segments are refused so a
// repository name can't reach another endpoint.
func repoPath(repo string) (string, error) {
	segments := strings.Split(repo, "/")
	for i, s := range segments {
		if s == "" || s == "." || s == ".." {
			return "", fmt.Errorf("invalid repository path %q", repo)
		}
		segments[i] = url.PathEscape(s)
	}
	return strings.Join(segments, "/"), nil
}

// escapeID escapes an ID, tag or branch name for one URL path segment.
func escapeID(id string) string { return url.PathEscape(id) }

// apiBase builds the https API root of a self-hosted service from the
// account's host ("git.example.com", optionally with a port or a path
// prefix) and the API's path. Hosts carrying credentials, a query or a
// fragment are refused.
func apiBase(host, apiPath string) (string, error) {
	// A pasted address is fine; only HTTPS is spoken.
	host = strings.TrimSuffix(strings.TrimPrefix(host, "https://"), "/")
	u, err := url.Parse("https://" + host)
	if err != nil {
		return "", fmt.Errorf("invalid host %q: %w", host, err)
	}
	switch {
	case u.Host == "" || strings.Contains(host, "://"):
		return "", fmt.Errorf("invalid host %q", host)
	case u.User != nil:
		return "", fmt.Errorf("host %q must not contain credentials", host)
	case u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(host, "#"):
		return "", fmt.Errorf("host %q must not contain a query or fragment", host)
	}
	return "https://" + u.Host + strings.TrimRight(u.EscapedPath(), "/") + apiPath, nil
}

// sameEndpoint reports whether next points under base: same scheme and
// host, and a path within base's. It guards pagination links so a reply
// can't send the credentials elsewhere.
func sameEndpoint(base, next string) bool {
	b, err := url.Parse(base)
	if err != nil {
		return false
	}
	n, err := url.Parse(next)
	if err != nil || n.User != nil {
		return false
	}
	if !strings.EqualFold(n.Scheme, b.Scheme) || !strings.EqualFold(n.Host, b.Host) {
		return false
	}
	if strings.Contains(n.Path+"/", "/../") {
		return false
	}
	return strings.HasPrefix(n.EscapedPath(), strings.TrimRight(b.EscapedPath(), "/")+"/")
}
