package components

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/theme"
)

// FieldStyle is the look of text fields and selects in forms.
func FieldStyle(overrides ...giode.Styles) giode.Styles {
	return giode.Styles{
		Background: theme.Field, Color: theme.Text, BorderColor: "transparent",
		BorderRadius: theme.Radius, Padding: giode.SymmetricInset(12, 9), FontSize: 13.5,
	}.With(overrides...)
}
