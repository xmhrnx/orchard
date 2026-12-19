package forge

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"orchard/internal/tools"
)

// CLILogins asks the provider's CLI to check all its configured hosts.
// Status can fail for one host and still report valid logins for others.
// Never log the raw output, which may include credential details.
func CLILogins(ctx context.Context, kind Kind) []Account {
	if kind.CLI() == "" {
		return nil
	}
	path, err := tools.Find(kind.CLI())
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	status := func(args ...string) string {
		cmd := configureCLI(exec.CommandContext(ctx, path, append([]string{"auth", "status"}, args...)...))
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	if kind == GitLab {
		out := status("--all")
		// Older glab checks every instance by default.
		if !strings.Contains(out, "unknown flag: --all") {
			return parseLogins(kind, out)
		}
	}
	return parseLogins(kind, status())
}

// The two tools share the text status format, including versions which
// predate JSON output. Only accept successful login lines, never headers,
// token lines or the name of a failed account.
func parseLogins(kind Kind, out string) []Account {
	var accounts []Account
	var active []Account
	for line := range strings.Lines(out) {
		line = strings.TrimSpace(line)
		if line == "- Active account: true" && len(accounts) > 0 {
			active = append(active, accounts[len(accounts)-1])
			accounts = accounts[:len(accounts)-1]
			continue
		}
		rest, ok := strings.CutPrefix(line, "✓ Logged in to ")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 3 || (fields[1] != "as" && fields[1] != "account") {
			continue
		}
		host, user := strings.ToLower(fields[0]), fields[2]
		if !validCLIHost(host) || strings.HasPrefix(user, "-") {
			continue
		}
		accounts = append(accounts, Account{Kind: kind, Host: host, Username: user, UseCLI: true})
	}
	return append(active, accounts...)
}
