//go:build !windows

package tools

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

var (
	loginOnce sync.Once
	loginDirs []string
)

// loginShellPath is the PATH the user's login shell sets up, read once
// the way editors do: macOS starts Dock and Finder apps with a bare
// system PATH, without what ~/.zprofile or ~/.zshrc add (Homebrew,
// ~/go/bin, ~/.local/bin, nvm, ...). It is nil when the shell can't be
// asked within a few seconds.
func loginShellPath() []string {
	loginOnce.Do(func() { loginDirs = askLoginShell() })
	return loginDirs
}

func askLoginShell() []string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
		if runtime.GOOS == "darwin" {
			shell = "/bin/zsh"
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	// Interactive and login, so both profile and rc files run; env
	// prints PATH colon-separated whatever the shell (fish included).
	//nolint:gosec // The user's own login shell.
	cmd := exec.CommandContext(ctx, shell, "-i", "-l", "-c", "env")
	cmd.Env = append(os.Environ(), "TERM=dumb")
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		return nil
	}
	return pathFromEnv(string(out))
}

// pathFromEnv reads PATH from env's output; shell start-up files may
// print other lines first, so the last PATH line wins.
func pathFromEnv(out string) []string {
	var path string
	for line := range strings.SplitSeq(out, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimRight(line, "\r"), "PATH="); ok {
			path = v
		}
	}
	if path == "" {
		return nil
	}
	return filepath.SplitList(path)
}
