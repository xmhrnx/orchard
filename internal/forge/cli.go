package forge

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"orchard/internal/tools"
)

// CLI is the provider's login tool, or empty for token-only services.
func (k Kind) CLI() string {
	switch k {
	case GitHub:
		return "gh"
	case GitLab:
		return "glab"
	default:
		return ""
	}
}

// CLIToken reads the signed-in account without touching the CLI's config files.
// Never include process output in errors. Even failed commands can print secrets.
func CLIToken(ctx context.Context, a Account) (string, error) {
	name := a.Kind.CLI()
	if name == "" {
		return "", errors.New("CLI sign-in is unavailable for this service")
	}
	if !validCLIHost(a.Host) {
		return "", errors.New("enter a hostname with an optional port, without a URL or path")
	}
	// gh aliases subdomains of github.com to its public login. Do not
	// send that credential to a different API or Git endpoint.
	host, _, _ := strings.Cut(strings.ToLower(a.Host), ":")
	if a.Kind == GitHub && strings.HasSuffix(host, ".github.com") {
		return "", errors.New("use github.com for your GitHub CLI account")
	}
	path, err := tools.Find(name)
	if err != nil {
		return "", fmt.Errorf("install %s or choose Access token", name)
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := cliCommand(ctx, path, a)
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%s sign-in: %w", name, ctx.Err())
	}
	if err == nil {
		if token := cliOutput(a.Kind, string(out)); token != "" {
			return token, nil
		}
	}
	return "", fmt.Errorf("no usable %s login for %s. Run %s auth login --hostname %s or choose Access token", name, a.Host, name, a.Host)
}

func validCLIHost(host string) bool {
	u, err := url.Parse("https://" + host)
	if err != nil || u.Host != host || u.Hostname() == "" || strings.HasPrefix(host, "-") || strings.HasSuffix(host, ":") {
		return false
	}
	if _, err := netip.ParseAddr(u.Hostname()); err != nil {
		for _, r := range u.Hostname() {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_') {
				return false
			}
		}
	}
	if u.Port() != "" {
		port, err := strconv.ParseUint(u.Port(), 10, 16)
		return err == nil && port > 0
	}
	return true
}

func cliCommand(ctx context.Context, path string, a Account) *exec.Cmd {
	var cmd *exec.Cmd
	if a.Kind == GitLab {
		// glab implements Git's credential protocol and refreshes OAuth when needed.
		cmd = exec.CommandContext(ctx, path, "auth", "git-credential", "get")
		cmd.Stdin = strings.NewReader("protocol=https\nhost=" + a.Host + "\n\n")
	} else {
		args := []string{"auth", "token", "--hostname", a.Host}
		if a.Username != "" {
			args = append(args, "--user", a.Username)
		}
		cmd = exec.CommandContext(ctx, path, args...)
	}
	return configureCLI(cmd)
}

func configureCLI(cmd *exec.Cmd) *exec.Cmd {
	// Ignore repository overrides and unscoped environment tokens. An app
	// launched from a shell must never forward those to a different host.
	cmd.Dir, _ = os.UserHomeDir()
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN",
			"GITLAB_TOKEN", "GITLAB_ACCESS_TOKEN", "OAUTH_TOKEN", "CI_JOB_TOKEN", "GLAB_TOKEN",
			"GITLAB_HOST", "GITLAB_REPO", "GH_HOST", "GH_REPO", "GLAB_IS_OAUTH2", "GIT_DIR", "GIT_WORK_TREE":
			continue
		}
		cmd.Env = append(cmd.Env, entry)
	}
	cmd.Env = append(cmd.Env, "PATH="+tools.SearchPath(), "GH_PROMPT_DISABLED=1", "GH_NO_UPDATE_NOTIFIER=1", "GLAB_CHECK_UPDATE=false", "NO_COLOR=1")
	cmd.WaitDelay = time.Second
	tools.HideWindow(cmd)
	return cmd
}

func cliOutput(k Kind, raw string) string {
	token := strings.TrimSpace(raw)
	if k == GitLab {
		token = ""
		for line := range strings.Lines(raw) {
			if value, ok := strings.CutPrefix(line, "password="); ok {
				token = strings.TrimSpace(value)
				break
			}
		}
	}
	for _, r := range token {
		if r <= 32 || r >= 127 {
			return ""
		}
	}
	return token
}
