package gitx

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

// Credential is a token git sends to one host over HTTPS.
type Credential struct {
	// Host is the host (and port, if any) the token belongs to; git
	// sends it to that host only.
	Host  string
	User  string
	Token string
}

// CredentialFunc returns the credential for the repository at dir, or
// an empty credential to use Git's configuration. Failure to resolve an
// explicitly linked CLI account stops the operation before Git can fall back.
type CredentialFunc func(ctx context.Context, dir string) (Credential, error)

var errSignIn = errors.New("account sign-in failed")

var (
	credMu      sync.RWMutex
	credentials CredentialFunc
)

// SetCredentials installs where git commands get tokens from. The
// workspace sets it once at start-up, from the connected accounts.
func SetCredentials(fn CredentialFunc) {
	credMu.Lock()
	credentials = fn
	credMu.Unlock()
}

func credentialFor(ctx context.Context, dir string) (Credential, error) {
	credMu.RLock()
	fn := credentials
	credMu.RUnlock()
	if fn == nil || dir == "" {
		return Credential{}, nil
	}
	return fn(ctx, dir)
}

// authenticate adds an HTTPS header for this host to Git's per-command
// configuration. Keep the encoded password out of argv and Error.Args.
// Append to any command configuration supplied by the parent process.
func (c Credential) authenticate(cmd *exec.Cmd) {
	if c.Token == "" || c.Host == "" {
		return
	}
	count, _ := strconv.Atoi(os.Getenv("GIT_CONFIG_COUNT"))
	index := strconv.Itoa(count)
	basic := base64.StdEncoding.EncodeToString([]byte(c.User + ":" + c.Token))
	cmd.Env = append(cmd.Env,
		"GIT_CONFIG_COUNT="+strconv.Itoa(count+1),
		"GIT_CONFIG_KEY_"+index+"=http.https://"+c.Host+"/.extraHeader",
		"GIT_CONFIG_VALUE_"+index+"=Authorization: Basic "+basic,
	)
}

// authErrorSigns are how git and hosting services word a refused login.
var authErrorSigns = []string{
	"authentication failed",
	"could not read username",
	"could not read password",
	"terminal prompts disabled",
	"access denied",
	"http basic: access denied",
	"the requested url returned error: 401",
	"the requested url returned error: 403",
	"permission denied (publickey",
	"invalid username or password",
	"you are not allowed to",
}

// IsAuthError reports whether git failed because the server wanted a
// login it didn't get.
func IsAuthError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errSignIn) {
		return true
	}
	msg := strings.ToLower(err.Error())
	if ge, ok := errors.AsType[*Error](err); ok {
		msg += " " + strings.ToLower(ge.Stderr)
	}
	for _, s := range authErrorSigns {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}
