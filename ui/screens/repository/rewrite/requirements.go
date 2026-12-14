package rewrite

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/env"
)

func (v *View) banner() giode.Element {
	tool := filterRepoReady()
	if !env.HasFilterRepo() {
		tool = missingFilterRepo()
	}
	return bannerView(tool)
}

// RewriteCard frames one history tool: a glyph, a title, what it does,
// and its controls.
func RewriteCard(icon, title, about string, needsFilterRepo bool, body ...giode.Element) giode.Element {

	kids := append([]giode.Element{rewriteCardRow(icon, title, about, needsFilterRepo)}, body...)
	return rewriteCardView(kids)
}
