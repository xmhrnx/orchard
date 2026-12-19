package forge

import "testing"

func TestCLIStatusLogins(t *testing.T) {
	gh := parseLogins(GitHub, `github.com
  ✓ Logged in to github.com account alice (keyring)
  - Active account: false
  - Token: secret
  ✓ Logged in to github.com account bob (keyring)
  - Active account: true
  X Failed to log in to github.com account carol (keyring)
  - Active account: false
github.work
  ✓ Logged in to github.work as dev (/path)
  ✓ Logged in to bad/host as ignored
`)
	if len(gh) != 3 || gh[0].Username != "bob" || gh[1].Username != "alice" || gh[2].Host != "github.work" {
		t.Fatalf("GitHub accounts: %+v", gh)
	}
	gl := parseLogins(GitLab, "gitlab.company:8443\r\n  ✓ Logged in to gitlab.company:8443 as some_user (keyring)\r\n  ✓ Token: secret\r\n")
	if len(gl) != 1 || !gl[0].UseCLI || gl[0].Kind != GitLab || gl[0].Username != "some_user" || gl[0].Host != "gitlab.company:8443" {
		t.Fatalf("GitLab accounts: %+v", gl)
	}
}
