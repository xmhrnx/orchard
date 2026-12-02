package components

import (
	"github.com/xmhrnx/giode"

	"orchard/ui/theme"
)

// SearchTrigger is the field-like button that opens the command
// palette, with its shortcut. Create it once.
func SearchTrigger(onClick func()) *giode.PressableElement {
	return giode.Pressable(func(s giode.PressState) giode.Element {
		border := theme.Hairline
		if s.Hovered {
			border = giode.Mix("theme.primary", "theme.border", 0.4)
		}
		return giode.Row(giode.Styles{
			Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap,
			Padding: giode.SymmetricInset(10, 6), BorderRadius: 9, Background: theme.Sunken,
			BorderWidth: 1, BorderColor: border, Transition: theme.HoverFade,
		},
			Glyph("search", 13, theme.Muted),
			giode.Box(giode.Styles{FlexGrow: 1}, giode.Text("Jump to…", giode.Styles{FontSize: 12.5, Color: theme.Muted})),
			Kbd("Mod+K"),
		)
	}).Label("Command palette").OnClick(func(giode.ClickEvent) { onClick() })
}
