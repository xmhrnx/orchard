package rewrite

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/internal/core"
	"orchard/ui/env"
)

// View gathers what plain git makes hard: erasing files and
// secrets from history, fixing identities, tidying commits and
// publishing the result.
type View struct {
	ctx     *rewriteContext
	purge   *PurgePathsCard
	scrub   *ScrubSecretsCard
	author  *AuthorCard
	strip   *StripBlobsCard
	squash  *SquashCard
	publish *PublishCard
	scroll  *scroll.Scroll
}

// New creates the view. Create it once.
func New(e *env.Env) *View {
	c := &rewriteContext{env: e, confirm: confirm()}
	v := &View{ctx: c}
	v.purge = NewPurgePathsCard(c)
	v.scrub = NewScrubSecretsCard(c)
	v.author = NewAuthorCard(c)
	v.strip = NewStripBlobsCard(c)
	v.squash = NewSquashCard(c)
	v.publish = NewPublishCard(c)
	v.scroll = newScroll(v)
	return v
}

// Open points the tools at a repository.
func (v *View) Open(r *core.RepoState) {
	if v.ctx.repo == nil || v.ctx.repo.ID != r.ID {
		v.purge.Reset()
		v.scrub.Reset()
		v.author.Reset()
		v.ctx.confirm.Close()
	}
	v.ctx.repo = r
}

// Layout draws the view.
func (v *View) Layout(gtx giode.Context) giode.Dimensions {
	return v.view().Layout(gtx)
}
