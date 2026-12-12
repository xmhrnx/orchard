//go:build integration

package repository

import (
	"fmt"
	"image"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/internal/store"
	"orchard/internal/tasks"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// Render the actual GOX views with Gio's in-memory event router. A local
// repository without remotes keeps the test independent of hosting accounts.
func TestRepositoryTabs(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git unavailable")
	}
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	st := store.OpenAt(filepath.Join(t.TempDir(), "state.json"))
	if err := st.Save(store.State{Repos: []store.Repo{{ID: "test", Path: dir, Name: "Test"}}}); err != nil {
		t.Fatal(err)
	}
	theme.Install()
	if err := theme.LoadFonts(); err != nil {
		t.Fatal(err)
	}
	if err := theme.LoadIcons(); err != nil {
		t.Fatal(err)
	}
	queue := make(chan func(), 64)
	ws, err := core.New(func(fn func()) { queue <- fn }, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	ws.SetActiveRepo("test")
	r := ws.Repo("test")
	ws.Refresh(r.ID)
	for !r.Loaded {
		select {
		case fn := <-queue:
			fn()
		case <-time.After(10 * time.Second):
			t.Fatal("status timed out")
		}
	}
	if r.Err != nil {
		t.Fatal(r.Err)
	}
	screen := New(&env.Env{WS: ws, Tasks: tasks.NewRunner(nil), Nav: &env.Navigator{}, Toasts: giode.Toaster()})
	screen.id = r.ID
	for _, view := range screen.views {
		t.Run(fmt.Sprintf("%T", view), func(t *testing.T) {
			view.Open(r)
			var ops op.Ops
			var router input.Router
			size := image.Pt(1040, 600)
			gtx := layout.Context{Ops: &ops, Source: router.Source(), Now: time.Now(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}
			var rendered image.Point
			giode.Frame(gtx, giode.Raw(func(gtx giode.Context) giode.Dimensions {
				dims := view.Layout(gtx)
				rendered = dims.Size
				return dims
			}))
			router.Frame(&ops)
			if rendered.X <= 0 || rendered.Y <= 0 {
				t.Fatalf("empty view %v", rendered)
			}
		})
	}
}
