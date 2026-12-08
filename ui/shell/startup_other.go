//go:build !windows

package shell

import "gioui.org/io/event"

// StartupCloak is Windows': elsewhere the window doesn't flash before
// its first frame.
func StartupCloak(post func(func())) func(event.Event) {
	return nil
}
