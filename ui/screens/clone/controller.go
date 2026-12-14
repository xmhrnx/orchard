package clone

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"orchard/ui/env"
)

// Screen brings repositories onto this computer: one by URL, or
// many at once from a connected account.
type Screen struct {
	env     *env.Env
	mode    *segmented.Control
	form    *CloneForm
	browser *RemoteBrowser
	jobs    *CloneJobs
	scroll  *scroll.Scroll
}

func (s *Screen) handleModeChange(i int) {
	if i == 1 {
		s.browser.Prefill()
	}
}

// New creates the page. Create it once.
func New(e *env.Env) *Screen {
	s := &Screen{env: e, jobs: NewCloneJobs(e)}
	s.form = NewCloneForm(e, s.jobs)
	s.browser = NewRemoteBrowser(e, s.jobs)
	s.mode = s.newMode()
	s.mode.Icons(linkIcon(), accountIcon())
	s.scroll = newScroll(func() giode.Element {
		return s.newStack()
	})
	return s
}

// Open readies the page each time it is shown: the destinations start
// at the default clone folder and the account list is brought up to
// date.
func (s *Screen) Open() {
	s.form.Prefill()
	if s.mode.Selected() == 1 {
		s.browser.Prefill()
	}
}

// Layout draws the page.
func (s *Screen) Layout(gtx giode.Context) giode.Dimensions {
	body := giode.Element(s.box())
	if s.mode.Selected() == 1 {
		body = s.bodyContent()
	}
	return s.view(body).Layout(gtx)
}
