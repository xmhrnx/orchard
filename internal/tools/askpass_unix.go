//go:build !windows

package tools

import (
	"os"
	"path/filepath"
	"runtime"
)

// askpassMac shows sudo's question in a macOS dialog.
//
//nolint:gosec // A prompt, not a password.
const askpassMac = `#!/bin/sh
exec /usr/bin/osascript \
  -e 'on run argv' \
  -e 'text returned of (display dialog ("Setting up build tools needs an administrator password." & return & return & (item 1 of argv)) default answer "" with hidden answer with title "Orchard" with icon caution buttons {"Cancel", "OK"} default button "OK")' \
  -e 'end run' "${1:-Password:}"
`

// askpassLinux shows sudo's question with whichever dialog tool the
// desktop has.
//
//nolint:gosec // A prompt, not a password.
const askpassLinux = `#!/bin/sh
msg="Setting up build tools needs your password.
${1:-Password:}"
if command -v zenity >/dev/null 2>&1; then exec zenity --password --title="Orchard: $msg"; fi
if command -v kdialog >/dev/null 2>&1; then exec kdialog --title Orchard --password "$msg"; fi
if command -v ssh-askpass >/dev/null 2>&1; then exec ssh-askpass "$msg"; fi
echo "No password dialog found: install zenity or kdialog, or run the same command in a terminal." >&2
exit 1
`

// AskpassEnv returns environment variables that make sudo, started
// without a terminal, ask for the password in a dialog: SUDO_ASKPASS
// pointing at a small script written to the user's cache folder, and
// DISPLAY, which sudo insists on before it uses one. It returns nil if
// the script can't be written.
func AskpassEnv() []string {
	script := askpassLinux
	if runtime.GOOS == "darwin" {
		script = askpassMac
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil
	}
	dir := filepath.Join(cache, "orchard")
	path := filepath.Join(dir, "askpass.sh")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil
	}
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		return nil
	}
	//nolint:gosec // sudo has to run it; only this user can.
	if err := os.Chmod(path, 0o700); err != nil {
		return nil
	}
	env := []string{"SUDO_ASKPASS=" + path}
	if os.Getenv("DISPLAY") == "" {
		// sudo only checks that it's set; the dialogs find their own
		// display (Wayland, or the Mac's window server).
		env = append(env, "DISPLAY=:0")
	}
	return env
}
