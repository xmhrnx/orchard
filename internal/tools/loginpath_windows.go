//go:build windows

package tools

// loginShellPath is nil on Windows: apps there get the user's full PATH
// from the system.
func loginShellPath() []string { return nil }
