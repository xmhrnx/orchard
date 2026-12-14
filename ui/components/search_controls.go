package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/ui/theme"
)

// SearchBox is a filter field with a magnifier and a clear button.
type SearchBox struct {
	field *input.Input
	clear *IconAction
}

// NewSearchBox creates a search field. Create it once.
func NewSearchBox(placeholder string) *SearchBox {
	s := &SearchBox{}
	s.bindControls(placeholder)
	return s
}

// Clear removes the current filter.
func (s *SearchBox) Clear() { s.field.SetText("") }

// Query is the current text.
func (s *SearchBox) Query() string { return s.field.Text() }

// Focus puts the caret in the field.
func (s *SearchBox) Focus() { s.field.Focus() }

// Layout draws the field.
func (s *SearchBox) Layout(gtx giode.Context) giode.Dimensions {
	border := theme.Hairline
	if s.field.Focused() {
		border = giode.Mix("theme.primary", "theme.border", 0.6)
	}

	return s.view(border).Layout(gtx)
}

// SearchTrigger is the field-like button that opens the command
// palette, with its shortcut. Create it once.
func SearchTrigger(onClick func()) *giode.PressableElement {
	return searchTriggerView(func(s giode.PressState) giode.Element {
		border := theme.Hairline
		if s.Hovered {
			border = giode.Mix("theme.primary", "theme.border", 0.4)
		}
		return searchTriggerRow(border)
	}, func(giode.ClickEvent) { onClick() })
}
