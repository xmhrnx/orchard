package coffer

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// Repository identifies the configured fetch remote, not a name supplied by
// project files. Support both URL and Git's SCP-style SSH remotes.
func Repository(remote string) (string, error) {
	bad := errors.New("Coffer needs a Git fetch remote with a host and owner/repository path")
	remote = strings.TrimSpace(remote)
	if !strings.Contains(remote, "://") {
		host, path, ok := strings.Cut(remote, ":")
		if !ok || strings.ContainsAny(host, "/\\") || strings.ContainsAny(path, "?#%") {
			return "", bad
		}
		remote = "ssh://" + host + "/" + strings.TrimPrefix(path, "/")
	}
	u, err := url.Parse(remote)
	if err != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" {
		return "", bad
	}
	host := strings.ToLower(u.Hostname())
	if !remoteHost.MatchString(host) {
		return "", bad
	}
	defaultPort := map[string]string{"https": "443", "http": "80", "ssh": "22", "git+ssh": "22", "git": "9418"}[u.Scheme]
	if defaultPort == "" {
		return "", bad
	}
	port := u.Port()
	if port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return "", bad
		}
		port = strconv.FormatUint(n, 10)
		if port != defaultPort {
			host += ":" + port
		}
	}
	path := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/"), ".git")
	parts := strings.Split(path, "/")
	if len(parts) < 2 || len(host)+len(path)+1 > 512 {
		return "", bad
	}
	for _, part := range parts {
		if part == "." || part == ".." || !remotePart.MatchString(part) {
			return "", bad
		}
	}
	if strings.EqualFold(u.Hostname(), "github.com") {
		path = strings.ToLower(path)
	}
	return host + "/" + path, nil
}
