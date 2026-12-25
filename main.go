// Command orchard is a desktop app for keeping every git repository on
// a computer up to date and in good shape.
package main

import (
	"image"
	"log"
	"runtime/debug"
	"runtime/metrics"
	"sync/atomic"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/securestore"

	"orchard/assets"
	"orchard/internal/core"
	"orchard/internal/selfupdate"
	"orchard/internal/store"
	"orchard/internal/tasks"
	"orchard/ui"
	"orchard/ui/shell"
	"orchard/ui/theme"
)

// Leave room for native window surfaces, GPU textures and mapped code.
// SetMemoryLimit covers only the Go runtime and preserves tighter user limits.
const goMemoryBudget = 48 << 20

func main() {
	if debug.SetMemoryLimit(-1) > goMemoryBudget {
		debug.SetMemoryLimit(goMemoryBudget)
	}
	// Collect twice as often as the default: the live heap is small, so the
	// extra work is slight and garbage no longer doubles it.
	debug.SetGCPercent(50)
	// Keep controls for nearby frames without retaining a long scroll history.
	giode.SetKeyedRetention(8)

	securestore.Service = "com.orchard.app"
	theme.Install()
	if err := theme.LoadFonts(); err != nil {
		log.Fatalf("loading fonts: %v", err)
	}
	if err := theme.LoadIcons(); err != nil {
		log.Fatalf("loading icons: %v", err)
	}
	st, err := store.Open()
	if err != nil {
		log.Fatalf("locating settings: %v", err)
	}

	var app *giode.App
	ws, loadErr := core.New(func(fn func()) { app.Post(fn) }, st, systemVault{})
	theme.SetDark(ws.Settings().Theme != "light")

	// Task output arrives on other goroutines; an empty Post redraws.
	runner := tasks.NewRunner(func() { app.Post(func() {}) })

	var root *ui.Root
	app = giode.New(giode.Config{
		Title:       "Orchard",
		Size:        image.Pt(1360, 860),
		MinSize:     image.Pt(980, 640),
		Resizable:   true,
		NativeFrame: shell.NativeFrame(),
		Center:      true,
		Background:  "theme.background",
		OnEvent:     shell.WindowEvents(func(fn func()) { app.Post(fn) }),
		Icon:        assets.Logo,
		Font:        theme.Sans,
		SingleInstanceLock: &giode.SingleInstanceLock{
			UniqueID: "12447727-40df-497e-a756-77312bcc2ccf",
		},
		OnReady: func() {
			root.Start()
			ws.Refresh()
			ws.StartAutoFetch(root.Env().ReportFailures)
			ws.StartWatching()
			root.Env().Fail("Loading saved state", loadErr)
		},
		OnFileDrop: func(paths []string) {
			ws.AddPaths(paths, func(added int, err error) {
				root.Env().Done("Added dropped repositories", err)
			})
		},
		OnShutdown: func() {
			runner.StopAll()
			ws.Close()
			root.Stop()
		},
	})
	root = ui.New(app, ws, runner)
	// Give unused heap pages back after a burst of activity. A one-shot
	// timer leaves a quiet window asleep and keeps GC off the UI goroutine.
	const idle = 4 * time.Second
	var trim *time.Timer
	var lastTrim atomic.Uint64
	trimIdle := func() {
		// The watcher also wakes the window every few seconds. Don't force
		// a full GC after each check when little has been allocated.
		const minAllocated = 8 << 20
		samples := []metrics.Sample{{Name: "/gc/heap/allocs:bytes"}}
		metrics.Read(samples)
		allocated, last := samples[0].Value.Uint64(), lastTrim.Load()
		if (last == 0 || allocated >= last+minAllocated) && lastTrim.CompareAndSwap(last, allocated) {
			debug.FreeOSMemory()
		}
	}
	view := func() giode.Element {
		if trim == nil {
			trim = time.AfterFunc(idle, trimIdle)
		} else {
			trim.Reset(idle)
		}
		return root.View()
	}
	if err := app.Run(selfupdate.Updates.Wrap(app, view)); err != nil {
		log.Fatal(err)
	}
}
