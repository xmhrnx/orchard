package components

import (
	"path/filepath"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
	"orchard/ui/theme"
)

// ChangeRow shows a changed file: a coloured status letter, the file
// name and its folder.
func ChangeRow(c gitx.FileChange, selected, hovered bool) giode.Element {
	fg := changeColor(c.Kind)
	bg := giode.Color("transparent")
	switch {
	case selected:
		bg = theme.Selected
	case hovered:
		bg = theme.Hover
	}
	dir := filepath.Dir(c.Path)
	if dir == "." {
		dir = ""
	}
	return changeRowView(bg, fg, c, dir)
}

func changeColor(k gitx.ChangeKind) giode.Color {
	switch k {
	case gitx.Added, gitx.Untracked:
		return theme.Success
	case gitx.Deleted:
		return theme.Danger
	case gitx.Renamed, gitx.Copied:
		return theme.Info
	case gitx.Conflicted:
		return theme.Warning
	}
	return theme.Accent
}

func diffLine(l gitx.DiffLine) giode.Element {
	fg, bg := theme.Text, giode.Color("transparent")
	switch l.Kind {
	case gitx.LineAdded:
		fg, bg = giode.Mix(string(theme.Success), "theme.text", 0.75), giode.Mix(string(theme.Success), "theme.surface", 0.12)
	case gitx.LineRemoved:
		fg, bg = giode.Mix(string(theme.Danger), "theme.text", 0.75), giode.Mix(string(theme.Danger), "theme.surface", 0.12)
	case gitx.LineHunk:
		fg, bg = theme.Info, theme.InfoSoft
	case gitx.LineMeta:
		fg = theme.Muted
	}
	lineText := l.Text
	if lineText == "" {
		lineText = " "
	}
	return diffLineView(bg, fg, lineText)
}
