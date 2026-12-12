package shell

import (
	"strings"

	"gioui.org/io/key"
	"github.com/xmhrnx/giode/v2"
)

func (c *CommandPalette) onKey(e key.Event) {
	if e.State != key.Press || len(c.shown) == 0 {
		return
	}
	switch e.Name {
	case key.NameUpArrow:
		c.cursor = (c.cursor + len(c.shown) - 1) % len(c.shown)
	case key.NameDownArrow:
		c.cursor = (c.cursor + 1) % len(c.shown)
	}
}

func (c *CommandPalette) run(i int) {
	c.refilter()
	if i < 0 || i >= len(c.shown) {
		return
	}
	cmd := c.shown[i]
	c.open = false
	giode.AfterLayout(cmd.Run)
}

// refilter keeps the commands whose title holds every word of the
// query, again only when the query changed.
func (c *CommandPalette) refilter() {
	if q := c.field.Text(); q != c.query {
		c.query = q
		c.shown = c.filter(q)
	}
}

// filter keeps commands whose title holds every word of query.
func (c *CommandPalette) filter(query string) []Command {
	words := strings.Fields(strings.ToLower(query))
	var out []Command
	for _, cmd := range c.all {
		title := strings.ToLower(cmd.Title + " " + cmd.Hint)
		ok := true
		for _, w := range words {
			if !strings.Contains(title, w) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, cmd)
			if len(out) == maxResults {
				break
			}
		}
	}
	return out
}
