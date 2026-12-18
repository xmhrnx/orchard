package forge

import (
	"net"
	"net/url"
	"strings"
)

// RemoteLocation is where a git remote URL points.
type RemoteLocation struct {
	Host string
	Repo string
}

// ParseRemote reads the host and "owner/name" path from any git remote
// URL form: https://host/owner/name.git, git@host:owner/name.git or
// ssh://git@host:22/owner/name. Local paths, Windows ones (C:\repo,
// C:/repo) included, aren't hosted remotes.
func ParseRemote(raw string) (RemoteLocation, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return RemoteLocation{}, false
	}
	if !strings.Contains(raw, "://") {
		return parseSCP(raw)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return RemoteLocation{}, false
	}
	if u.Scheme == "https" && u.Port() != "" {
		return newLocation(u.Host, u.Path)
	}
	return newLocation(u.Hostname(), u.Path)
}

// parseSCP reads the scp-like form [user@]host:path. As in git, a slash
// before the first colon makes it a local path, and so does a single
// letter host, which is a Windows drive.
func parseSCP(raw string) (RemoteLocation, bool) {
	at := strings.Index(raw, "@")
	colon := strings.Index(raw, ":")
	if colon < 0 || colon < at || strings.ContainsAny(raw[:colon], `/\`) {
		return RemoteLocation{}, false
	}
	host := raw[at+1 : colon]
	if len(host) == 1 && isLetter(host[0]) {
		return RemoteLocation{}, false
	}
	return newLocation(host, raw[colon+1:])
}

func isLetter(b byte) bool { return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

func newLocation(host, path string) (RemoteLocation, bool) {
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	if host == "" || !strings.Contains(path, "/") || strings.Contains(path, `\`) {
		return RemoteLocation{}, false
	}
	return RemoteLocation{Host: strings.ToLower(host), Repo: path}, true
}

// MatchAccount returns the account for a remote's host, if any.
func MatchAccount(accounts []Account, loc RemoteLocation) (Account, bool) {
	for _, a := range accounts {
		if strings.EqualFold(a.Host, loc.Host) || (a.Kind == GitHub && loc.Host == "github.com" && a.Host == "") {
			return a, true
		}
	}
	// Preserve legacy hostname-only accounts for alternate HTTPS ports.
	if host, _, err := net.SplitHostPort(loc.Host); err == nil {
		for _, a := range accounts {
			if !a.UseCLI && strings.EqualFold(a.Host, host) {
				return a, true
			}
		}
	}
	return Account{}, false
}
