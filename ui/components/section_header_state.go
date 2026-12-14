package components

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/theme"
)

// SectionInfo is what a list section header shows.
type SectionInfo struct {
	Icon      string
	Title     string
	Count     int
	Behind    int
	Collapsed bool
}

// SectionHeader titles a section of the repository list: click to fold
// it away, with a quick update for everything in it.
type SectionHeader struct {
	info     SectionInfo
	onToggle func()
	onUpdate func()
	press    *giode.PressableElement
	update   *IconAction
}

// SectionHeaderFor returns the header of section key, keeping its state.
// The callbacks may change between frames.
func SectionHeaderFor(key string, info SectionInfo, onToggle, onUpdate func()) *SectionHeader {
	h := giode.Keyed("section-header", key, func() *SectionHeader {
		h := &SectionHeader{}
		h.update = update(func() { h.onUpdate() })
		h.press = h.newPress(key, func(giode.ClickEvent) { h.onToggle() })
		return h
	})
	h.info, h.onToggle, h.onUpdate = info, onToggle, onUpdate
	return h
}

func (h *SectionHeader) content(s giode.PressState) giode.Element {
	i := h.info
	chevron, fg := "chevron-down", theme.Text
	if i.Collapsed {
		chevron = "chevron-right"
	}
	if s.Hovered {
		fg = theme.Primary
	}

	return h.contentView(chevron, i, fg)
}

// Layout draws the header.
func (h *SectionHeader) Layout(gtx giode.Context) giode.Dimensions { return h.press.Layout(gtx) }
