package shell

import (
	"time"
	"unsafe"

	"gioui.org/app"
	"gioui.org/io/event"
	"golang.org/x/sys/windows"
)

// startupCloak hides the window from the screen until it has been
// drawn once.
type startupCloak struct {
	post   func(func())
	hwnd   uintptr
	shown  bool
	queued bool
}

// dwmwaCloak is DWMWA_CLOAK: a cloaked window exists and is composed
// but not shown.
const dwmwaCloak = 13

// cloakLimit uncloaks the window even if no frame arrives, so a stalled
// first frame never leaves it invisible.
const cloakLimit = 2 * time.Second

var procDwmSetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

// StartupCloak returns a window event observer for giode's OnEvent that
// keeps the window from flashing white on startup. Gio shows the window
// before its frame is styled and its first frame is drawn, so for a
// moment it is plain white. The window is cloaked as soon as it exists
// and uncloaked once the first frame and the styled frame are on screen.
// post runs a function on the UI goroutine at the start of the next
// frame.
func StartupCloak(post func(func())) func(event.Event) {
	c := &startupCloak{post: post}
	return c.observe
}

func (c *startupCloak) observe(e event.Event) {
	if c.shown {
		return
	}
	switch e := e.(type) {
	case app.Win32ViewEvent:
		if e.HWND == 0 || c.hwnd != 0 {
			return
		}
		c.hwnd = e.HWND
		if !c.setCloak(true) {
			c.shown = true
			return
		}
		time.AfterFunc(cloakLimit, func() { c.post(c.uncloak) })
	case app.FrameEvent:
		// The first frame is drawn and the frame styled after this
		// event is handled; the posted call runs at the next one.
		if c.hwnd != 0 && !c.queued {
			c.queued = true
			c.post(c.uncloak)
		}
	}
}

func (c *startupCloak) uncloak() {
	if c.shown {
		return
	}
	c.shown = true
	c.setCloak(false)
}

// setCloak cloaks or uncloaks the window, reporting whether DWM did it
// (it doesn't before Windows 8).
func (c *startupCloak) setCloak(on bool) bool {
	if procDwmSetWindowAttribute.Find() != nil {
		return false
	}
	v := uint32(0)
	if on {
		v = 1
	}
	r, _, _ := procDwmSetWindowAttribute.Call(c.hwnd, dwmwaCloak, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	return r == 0
}
