package gitx

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestCommandSendsTheTokenOnlyToItsHost(t *testing.T) {
	SetCredentials(func(dir string) (Credential, bool) {
		if dir == "/work/app" {
			return Credential{Host: "gitlab.work.example", User: "oauth2", Token: "glpat-1"}, true
		}
		return Credential{}, false
	})
	defer SetCredentials(nil)

	args := strings.Join(command(context.Background(), "/work/app", "fetch").Args, " ")
	basic := base64.StdEncoding.EncodeToString([]byte("oauth2:glpat-1"))
	want := "-c http.https://gitlab.work.example/.extraHeader=Authorization: Basic " + basic + " fetch"
	if !strings.Contains(args, want) {
		t.Fatalf("args = %q, want %q", args, want)
	}
	if strings.Contains(args, "http.extraHeader") {
		t.Error("header not scoped to the host")
	}
	if other := strings.Join(command(context.Background(), "/elsewhere", "fetch").Args, " "); strings.Contains(other, "extraHeader") {
		t.Errorf("token sent for another repository: %q", other)
	}
	env := strings.Join(command(context.Background(), "/work/app", "fetch").Env, "\n")
	for _, v := range []string{"GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never"} {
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
