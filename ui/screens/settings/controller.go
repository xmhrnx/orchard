package settings

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/numberinput"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"orchard/internal/gitx"
	"orchard/internal/store"
	"orchard/ui/components"
	"orchard/ui/env"
)

var pullStrategies = []gitx.PullStrategy{gitx.PullFastForward, gitx.PullRebase, gitx.PullMerge}

// Screen holds the preferences. Every change saves at once.
type Screen struct {
	env         *env.Env
	Updates     *Updates
	themeMode   *segmented.Control
	strategy    *segmented.Control
	autostash   *toggle.Switch
	preferSSH   *toggle.Switch
	concurrency *numberinput.NumberInput
	autoFetch   *numberinput.NumberInput
	scanDepth   *numberinput.NumberInput
	cloneDir    *components.FolderField
	saveDir     *giode.ButtonElement
	gitVersion  string
	scroll      *scroll.Scroll
}

// New creates the page; setDark applies a theme choice.
// Create it once.
func New(e *env.Env, setDark func(bool)) *Screen {
	s := &Screen{env: e, Updates: newUpdates(e, giode.AppVersion)}
	set := func(change func(*store.Settings)) { e.Fail("Saving settings", e.WS.UpdateSettings(change)) }
	cur := e.WS.Settings()

	s.themeMode = newThemeMode(func(i int) { setDark(i == 0) })
	s.themeMode.Icons(moonIcon(), sunIcon())
	s.strategy = newStrategy(func(i int) {
		set(func(st *store.Settings) { st.PullStrategy = pullStrategies[i] })
	})
	for i, p := range pullStrategies {
		if p == cur.PullStrategy {
			s.strategy.SetSelected(i)
		}
	}
	s.autostash = newAutostash(func(on bool) { set(func(st *store.Settings) { st.AutoStash = on }) })
	s.autostash.SetChecked(cur.AutoStash)
	s.preferSSH = newPreferSSH(func(on bool) { set(func(st *store.Settings) { st.PreferSSH = on }) })
	s.preferSSH.SetChecked(cur.PreferSSH)
	s.concurrency = newConcurrency(cur, func(v float64) { set(func(st *store.Settings) { st.Concurrency = int(v) }) })
	s.autoFetch = newAutoFetch(cur, func(v float64) { set(func(st *store.Settings) { st.BackgroundFetchMinutes = int(v) }) })
	s.scanDepth = newScanDepth(cur, func(v float64) { set(func(st *store.Settings) { st.ScanDepth = int(v) }) })
	s.cloneDir = newCloneDir(e)
	s.cloneDir.SetPath(cur.CloneDir)
	s.saveDir = newSaveDir(func() {
		dir := s.cloneDir.Path()
		set(func(st *store.Settings) { st.CloneDir = dir })
		e.Toasts.Show(giode.ToastSuccess, "Default clone folder saved")
	})
	s.scroll = s.newScroll()
	go func() {
		v, err := gitx.Version(context.Background())
		e.App.Post(func() {
			s.gitVersion = v
			if err != nil {
				s.gitVersion = "not found: install git and restart Orchard"
			}
		})
	}()
	return s
}

// Layout draws the page.
func (s *Screen) Layout(gtx giode.Context) giode.Dimensions {
	return s.view().Layout(gtx)
}
