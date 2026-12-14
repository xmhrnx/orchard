package pull

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/ui/components"
)

func (v *View) row(p forge.PullRequest) giode.Element {
	return v.rowView(p, func() giode.Element {

		return pullRowContent(p, []components.MenuItem{components.MenuItem{Icon: "external", Label: "Open in browser", Run: func() { v.env.OpenURL(p.WebURL) }}, components.MenuItem{Icon: "copy", Label: "Copy link", Run: func() { v.env.Copy("Link", p.WebURL) }}})
	})
}
