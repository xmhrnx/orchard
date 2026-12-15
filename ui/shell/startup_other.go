//go:build !windows && (!darwin || ios || !cgo)

package shell

import "gioui.org/io/event"

// WindowEvents is unused on platforms without native window setup.
func WindowEvents(post func(func())) func(event.Event) {
	return nil
}
