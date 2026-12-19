package release

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/internal/forge"
	"orchard/ui/components"
	"orchard/ui/env"
	"orchard/ui/theme"
)

// ReleaseActions are what the release panel can ask its view to do.
type ReleaseActions struct {
	Publish  func(forge.Release)
	Recreate func(forge.Release)
	Delete   func(forge.Release)
	Close    func()
}

// ReleasePanel shows one release beside the list: its notes rendered as
// Markdown, its downloads and its actions.
type ReleasePanel struct {
	env      *env.Env
	release  forge.Release
	act      ReleaseActions
	body     *scroll.Scroll
	close    *components.IconAction
	open     *components.IconAction
	publish  *giode.ButtonElement
	recreate *giode.ButtonElement
	remove   *giode.ButtonElement
}

func (p *ReleasePanel) handleRecreate() { p.act.Recreate(p.release) }

func (p *ReleasePanel) handleOpen() { p.env.OpenURL(p.release.WebURL) }

// NewReleasePanel creates the panel. Create it once.
func NewReleasePanel(e *env.Env, act ReleaseActions) *ReleasePanel {
	p := &ReleasePanel{env: e, act: act}
	p.bindControls(act)
	p.publish = releasePanelPublish(func() { act.Publish(p.release) })
	p.remove = releasePanelRemove(func() { act.Delete(p.release) })
	p.body = p.newBody()
	return p
}

// Show puts a release in the panel.
func (p *ReleasePanel) Show(r forge.Release) {
	p.release = r
	p.body.ScrollTo(0)
}

// ID is the release shown.
func (p *ReleasePanel) ID() string { return p.release.ID }

// Layout draws the panel.
func (p *ReleasePanel) Layout(gtx giode.Context) giode.Dimensions {
	r := p.release

	by := "by " + r.Author
	if r.Author == "" {
		by = ""
	}
	when := r.Published
	if when.IsZero() {
		when = r.Created
	}
	return p.view(r, by, when).Layout(gtx)
}

func releaseTitle(r forge.Release) string {
	if r.Name != "" {
		return r.Name
	}
	return r.Tag
}

func (p *ReleasePanel) content() giode.Element {
	r := p.release
	notes := r.Notes
	if strings.TrimSpace(notes) == "" {
		notes = "_No release notes._"
	}

	return p.contentView(notes, r)
}

func (p *ReleasePanel) assetRows() []giode.Element {
	rows := make([]giode.Element, 0, len(p.release.Assets))
	for _, a := range p.release.Assets {
		rows = append(rows, p.asset(a))
	}
	return rows
}

func (p *ReleasePanel) asset(a forge.ReleaseAsset) giode.Element {
	meta := []string{}
	if a.Size > 0 {
		meta = append(meta, components.Size(a.Size))
	}
	if a.Downloads > 0 {
		meta = append(meta, fmt.Sprintf("%d downloads", a.Downloads))
	}
	return giode.Keyed("release-asset", p.release.ID+"/"+a.Name, func() *giode.PressableElement {
		return assetPressable(a, func(s giode.PressState) giode.Element {
			bg := theme.Raised
			if s.Hovered {
				bg = theme.Hover
			}
			return assetRowContent(bg, a, meta)
		}, func(giode.ClickEvent) { p.env.OpenURL(a.URL) })
	})
}
