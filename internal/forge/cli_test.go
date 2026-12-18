package forge

import (
	"io"
	"slices"
	"strings"
	"testing"
)

func TestCLICommand(t *testing.T) {
	for _, key := range []string{"GH_TOKEN", "GITHUB_ENTERPRISE_TOKEN", "GITLAB_ACCESS_TOKEN", "GITLAB_TOKEN", "CI_JOB_TOKEN", "OAUTH_TOKEN", "GITLAB_REPO"} {
		t.Setenv(key, "unexpected-override")
	}
	for _, tc := range []struct {
		account Account
		args    []string
		input   string
	}{
		{Account{Kind: GitHub, Host: "github.com"}, []string{"gh", "auth", "token", "--hostname", "github.com"}, ""},
		{Account{Kind: GitHub, Host: "git.work", Username: "alice"}, []string{"gh", "auth", "token", "--hostname", "git.work", "--user", "alice"}, ""},
		{Account{Kind: GitLab, Host: "git.work:8443", Username: "alice"}, []string{"glab", "auth", "git-credential", "get"}, "protocol=https\nhost=git.work:8443\n\n"},
	} {
		cmd := cliCommand(t.Context(), tc.account.Kind.CLI(), tc.account)
		if !slices.Equal(cmd.Args, tc.args) {
			t.Errorf("arguments %v", cmd.Args)
		}
		if strings.Contains(strings.Join(cmd.Env, "\n"), "unexpected-override") {
			t.Error("inherited environment override")
		}
		var got string
		if cmd.Stdin != nil {
			raw, err := io.ReadAll(cmd.Stdin)
			if err != nil {
				t.Fatal(err)
			}
			got = string(raw)
		}
		if got != tc.input {
			t.Errorf("input = %q", got)
		}
	}
}

func TestCLIOutput(t *testing.T) {
	for _, tc := range []struct {
		k            Kind
		output, want string
	}{
		{GitHub, "sample\r\n", "sample"},
		{GitHub, "warning\nsample\n", ""},
		{GitHub, "", ""},
		{GitLab, "capability[]=authtype\r\nusername=oauth2\r\noauth_refresh_token=private\r\npassword=sample=\r\npassword_expiry_utc=123\r\n", "sample="},
		{GitLab, "username=oauth2\noauth_refresh_token=private\n", ""},
		{GitLab, "password=\n", ""},
	} {
		if cliOutput(tc.k, tc.output) != tc.want {
			t.Errorf("unexpected %s credential parsed", tc.k)
		}
	}
}

func TestCLITokenRejectsInvalidHosts(t *testing.T) {
	for _, host := range []string{"", "-x", "gitlab.com/other", "user@site", "host:", "gitlab.com\npassword=x", "gitlab.com?foo", "https://gitlab.com", "gitlab.com#other", "host:bad", "host:99999", "site;cmd"} {
		if validCLIHost(host) {
			t.Errorf("accepted %q", host)
		}
	}
	for _, host := range []string{"github.com", "git.work:8443", "[::1]:444"} {
		if !validCLIHost(host) {
			t.Errorf("rejected %q", host)
		}
	}
	if _, err := CLIToken(t.Context(), Account{Kind: GitHub, Host: "alias.github.com"}); err == nil {
		t.Fatal("accepted a public login alias")
	}
	for _, k := range []Kind{Gitea, Bitbucket} {
		if _, err := CLIToken(t.Context(), Account{Kind: k, Host: DefaultHost(k)}); err == nil {
			t.Errorf("accepted %s", k)
		}
	}
}

func TestMatchAccountWithHTTPSPort(t *testing.T) {
	loc, ok := ParseRemote("https://git.work:9443/group/project.git")
	if !ok {
		t.Fatal("missing remote")
	}
	plain := Account{Kind: GitLab, Host: "git.work", UseCLI: true}
	port := Account{Kind: GitLab, Host: "git.work:9443", UseCLI: true}
	if _, ok := MatchAccount([]Account{plain}, loc); ok {
		t.Fatal("CLI account matched another port")
	}
	if got, ok := MatchAccount([]Account{plain, port}, loc); !ok || got != port {
		t.Fatal("missing exact account")
	}
}
