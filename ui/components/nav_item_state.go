package components

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/theme"
)

// NavItem is a sidebar destination with a glyph, a label, an optional
// count and a glowing marker while active.
type NavItem struct {
	press  *giode.PressableElement
	icon   string
	label  string
	active func() bool
	count  func() int
}

// NewNavItem creates a sidebar entry. Create it once.
func NewNavItem(icon, label string, active func() bool, count func() int, onClick func()) *NavItem {
	n := &NavItem{icon: icon, label: label, active: active, count: count}
	n.press = n.newPress(label, func(giode.ClickEvent) { onClick() })
	return n
}

func (n *NavItem) content(s giode.PressState) giode.Element {
	on := n.active()
	fg, bg, marker := theme.Muted, giode.Color("transparent"), giode.Color("transparent")
	switch {
	case on:
		fg, bg, marker = theme.Text, theme.Selected, theme.Primary
	case s.Hovered:
		fg, bg = theme.Text, theme.Hover
	}
	iconColor := fg
	if on {
		iconColor = theme.Primary
	}
	count := 0
	if n.count != nil {
		count = n.count()
	}

	return n.contentView(bg, marker, iconColor, fg, count)
}

// Layout draws the entry.
func (n *NavItem) Layout(gtx giode.Context) giode.Dimensions { return n.press.Layout(gtx) }
