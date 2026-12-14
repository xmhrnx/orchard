package rewrite

import (
	"context"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
)

// PublishCard force-pushes a rewritten history, the last step that
// makes a rewrite reach the server.
type PublishCard struct {
	ctx *rewriteContext
	run *giode.ButtonElement
}

// NewPublishCard creates the card. Create it once.
func NewPublishCard(c *rewriteContext) *PublishCard {
	p := &PublishCard{ctx: c}
	p.run = p.newRun()
	return p
}

func (p *PublishCard) confirm() {
	p.ctx.guarded("Replace history on origin?",
		"Every branch and tag on origin will be overwritten with your local ones. Commits that exist only on the server are lost.",
		"Force-push", "Force-pushing", "History published", func(ctx context.Context, path string) error {
			return gitx.ForcePushAll(ctx, path, "origin")
		})
}

// Layout draws the card.
func (p *PublishCard) Layout(gtx giode.Context) giode.Dimensions {
	return p.view().Layout(gtx)
}
