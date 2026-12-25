package shell

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/ui/theme"
)

// Command is an entry of the command palette.
type Command struct {
	Icon  string
	Title string
	Hint  string
	Run   func()
}

// CommandPalette is the Mod+K launcher: type to filter repositories and
// actions, arrows to move, Enter to run.
type CommandPalette struct {
	open     bool
	field    *input.Input
	dlg      *dialog.Dialog
	commands func() []Command
	all      []Command
	query    string
	shown    []Command
	cursor   int
}

// maxResults keeps the palette compact.
const maxResults = 9

func (c *CommandPalette) handleFieldSubmit(string) { c.run(c.cursor) }

// NewCommandPalette creates the palette; commands is read each time it
// opens. Create it once.
func NewCommandPalette(commands func() []Command) *CommandPalette {
	c := &CommandPalette{commands: commands}
	c.bindControls()
	return c
}

// Open shows the palette with an empty query.
func (c *CommandPalette) Open() {
	c.field.SetText("")
	c.all = c.commands()
	c.query, c.shown = "", c.filter("")
	c.cursor = 0
	c.open = true
	c.field.Focus()
}

func (c *CommandPalette) content() giode.Element {
	c.refilter()
	if c.cursor >= len(c.shown) {
		c.cursor = 0
	}
	rows := []giode.Element{
		c.contentRow(),
		commandDivider(),
	}
	for i := range c.shown {
		rows = append(rows, c.row(i))
	}
	if len(c.shown) == 0 {
		rows = append(rows, noCommands())
	}
	return commandResults(rows)
}

// Layout draws the palette while open.
func (c *CommandPalette) Layout(gtx giode.Context) giode.Dimensions {
	if !c.open {
		c.all = nil // Two commands a repository; nothing needs them until it opens.
	}
	return c.dlg.Layout(gtx)
}

func (c *CommandPalette) row(i int) giode.Element {
	return giode.Keyed("palette-row", i, func() *giode.PressableElement {
		return rowPressable(func(s giode.PressState) giode.Element {
			if i >= len(c.shown) {
				return commandRowBox()
			}
			cur := c.shown[i]
			if s.Hovered && c.cursor != i {
				c.cursor = i
			}
			bg, fg := giode.Color("transparent"), theme.Muted
			if c.cursor == i {
				bg, fg = theme.Selected, theme.Primary
			}
			return commandRowContent(bg, cur, fg)
		}, func(giode.ClickEvent) { c.run(i) })
	})
}
