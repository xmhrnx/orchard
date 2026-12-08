// Package tools finds the developer tools Orchard runs (git, giode, go,
// npm, ...), also where a desktop app's PATH doesn't reach.
package tools

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// extraDirs are where developer tools often live but a desktop app's
// PATH may not reach: apps launched from the Dock, Finder or Start menu
// don't read the shell profile that adds them.
func extraDirs() []string {
	home, _ := os.UserHomeDir()
	dirs := []string{filepath.Join(home, "go", "bin")}
	if gopath := os.Getenv("GOPATH"); gopath != "" {
		dirs = append(dirs, filepath.Join(gopath, "bin"))
	}
	switch runtime.GOOS {
	case "darwin":
		dirs = append(dirs, filepath.Join(home, ".local", "bin"), "/opt/homebrew/bin", "/usr/local/bin",
			"/usr/local/go/bin", filepath.Join(home, ".bun", "bin"))
	case "linux":
		dirs = append(dirs, filepath.Join(home, ".local", "bin"), "/usr/local/go/bin", "/usr/local/bin",
			filepath.Join(home, ".bun", "bin"))
	case "windows":
		dirs = append(dirs, `C:\Program Files\Go\bin`, `C:\Program Files\nodejs`, filepath.Join(os.Getenv("APPDATA"), "npm"))
	}
	return dirs
}

// SearchPath is where Orchard looks for tools, and the PATH it gives the
// commands it runs: the login shell's PATH first, so a tool resolves as
// it does in a terminal, then the app's own PATH, then the usual
// install folders.
func SearchPath() string {
	var parts []string
	seen := map[string]bool{}
	// Relative entries are dropped: they'd resolve against whatever
	// folder a command runs in, e.g. when HOME or APPDATA is unset.
	add := func(dirs []string) {
		for _, d := range dirs {
			if filepath.IsAbs(d) && !seen[d] {
				seen[d] = true
				parts = append(parts, d)
			}
		}
	}
	add(loginShellPath())
	add(filepath.SplitList(os.Getenv("PATH")))
	add(extraDirs())
	return strings.Join(parts, string(os.PathListSeparator))
}

// Find locates a program on SearchPath.
func Find(name string) (string, error) {
	exts := []string{""}
	if runtime.GOOS == "windows" {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
		exts = []string{".exe", ".cmd", ".bat"}
	}
	for _, dir := range filepath.SplitList(SearchPath()) {
		for _, ext := range exts {
			p := filepath.Join(dir, name+ext)
			if info, err := os.Stat(p); err == nil && !info.IsDir() && (runtime.GOOS == "windows" || info.Mode()&0o111 != 0) {
				return p, nil
			}
		}
	}
	return "", &exec.Error{Name: name, Err: exec.ErrNotFound}
}
