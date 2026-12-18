package gitx

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCommandSendsTheTokenOnlyToItsHost(t *testing.T) {
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "test.keep")
	t.Setenv("GIT_CONFIG_VALUE_0", "existing")
	SetCredentials(func(_ context.Context, dir string) (Credential, error) {
		if dir == "/work/app" {
			return Credential{Host: "gitlab.work.example", User: "oauth2", Token: "glpat-1"}, nil
		}
		return Credential{}, nil
	})
	defer SetCredentials(nil)

	command := func(ctx context.Context, dir string, args ...string) *exec.Cmd {
		cmd, err := authenticatedCommand(ctx, dir, args...)
		if err != nil {
			t.Fatal(err)
		}
		return cmd
	}
	cmd := command(t.Context(), "/work/app", "fetch")
	basic := base64.StdEncoding.EncodeToString([]byte("oauth2:glpat-1"))
	if strings.Contains(strings.Join(cmd.Args, " "), basic) {
		t.Fatal("token leaked into command arguments")
	}
	for _, other := range []*exec.Cmd{
		command(t.Context(), "/elsewhere", "fetch"),
		command(t.Context(), "/work/app", "status"),
		command(t.Context(), "/work/app", "commit"),
	} {
		if strings.Contains(strings.Join(other.Env, "\n"), basic) {
			t.Fatal("unexpected credential on local or unrelated operation")
		}
	}
	env := strings.Join(cmd.Env, "\n")
	for _, v := range []string{
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=test.keep",
		"GIT_CONFIG_KEY_1=http.https://gitlab.work.example/.extraHeader",
		"GIT_CONFIG_VALUE_1=Authorization: Basic " + basic,
		"GIT_TERMINAL_PROMPT=0",
		"GCM_INTERACTIVE=never",
	} {
		if !strings.Contains(env, v) {
			t.Errorf("env lacks %s", v)
		}
	}
}

func TestIsAuthError(t *testing.T) {
	yes := []string{
		"remote: HTTP Basic: Access denied\nfatal: Authentication failed for 'https://gitlab.work.example/x.git/'",
		"fatal: could not read Username for 'https://gitlab.work.example': terminal prompts disabled",
		"fatal: unable to access 'https://h/x.git/': The requested URL returned error: 403",
	}
	for _, s := range yes {
		if !IsAuthError(&Error{Args: []string{"fetch"}, Stderr: s, Err: errors.New("exit status 128")}) {
			t.Errorf("not recognised as a refused login: %q", s)
		}
	}
	if IsAuthError(&Error{Stderr: "fatal: not possible to fast-forward, aborting.", Err: errors.New("x")}) {
		t.Error("a merge failure counted as a login problem")
	}
}

func TestGitResolvesHeaderForTheConfiguredHost(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git unavailable")
	}
	t.Setenv("GIT_CONFIG_COUNT", "0")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_PARAMETERS", "")
	dir := t.TempDir()
	cred := Credential{Host: "git.example.org:8443", User: "test", Token: "sample"}
	for _, url := range []string{"https://git.example.org:8443/a/b", "https://git.example.org/a/b", "https://other.example.org/a/b", "http://git.example.org:8443/a/b"} {
		cmd := command(t.Context(), dir, "config", "--get-urlmatch", "http.extraHeader", url)
		cred.authenticate(cmd)
		out, err := cmd.Output()
		if url == "https://git.example.org:8443/a/b" {
			if err != nil || strings.TrimSpace(string(out)) != "Authorization: Basic "+base64.StdEncoding.EncodeToString([]byte("test:sample")) {
				t.Fatalf("Git did not apply the credential to %s: %v", url, err)
			}
		} else if err == nil || len(out) != 0 {
			t.Fatalf("Git applied credentials to %s", url)
		}
	}
}

func TestCredentialErrorStopsGit(t *testing.T) {
	SetCredentials(func(context.Context, string) (Credential, error) { return Credential{}, errors.New("signed out") })
	defer SetCredentials(nil)
	for _, op := range []string{"push", "fetch", "pull", "ls-remote"} {
		cmd, err := authenticatedCommand(t.Context(), "work", op)
		if cmd != nil || !IsAuthError(err) {
			t.Errorf("%s could fall back to another login", op)
		}
	}
	if _, err := authenticatedCommand(t.Context(), "work", "status"); err != nil {
		t.Fatal(err)
	}
}
