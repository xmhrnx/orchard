package project

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/tasks"
	"orchard/ui/components"
	"orchard/ui/env"
)

// consoleHeight is the console's height while open, in dp.
const consoleHeight = 280

// ConsolePanel shows the output of a repository's tasks under its
// page: a chip per task, the chosen task's output following its end,
// and buttons to stop, run again or dismiss it.
type ConsolePanel struct {
	env      *env.Env
	repoID   func() string
	selected map[string]int
	newest   map[string]int
	hidden   map[string]bool
	snap     tasks.Snapshot
	shown    *tasks.Task
	version  uint64
	list     *giode.LazyListElement
	stop     *giode.ButtonElement
	again    *giode.ButtonElement
	dismiss  *components.IconAction
	copy     *components.IconAction
	hide     *components.IconAction
}

func (c *ConsolePanel) listCount() int { return len(c.snap.Lines) }

func (c *ConsolePanel) listKey(i int) any { return c.snap.Dropped + i }

func (c *ConsolePanel) listItem(i int) giode.Element { return consoleLine(c.snap.Lines[i]) }

func (c *ConsolePanel) handleStop() {
	if t := c.task(); t != nil {
		t.Stop()
	}
}

func (c *ConsolePanel) handleDismiss() {
	if t := c.task(); t != nil {
		c.env.Tasks.Remove(t)
	}
}

func (c *ConsolePanel) handleHide() { c.hidden[c.repoID()] = true }

// NewConsolePanel creates the console. Create it once.
func NewConsolePanel(e *env.Env, repoID func() string) *ConsolePanel {
	c := &ConsolePanel{env: e, repoID: repoID, selected: map[string]int{}, newest: map[string]int{}, hidden: map[string]bool{}}
	c.bindControls()
	return c
}

// Layout draws the console.
func (c *ConsolePanel) Layout(gtx giode.Context) giode.Dimensions {
	c.follow()
	if !c.Visible() {
		c.snap, c.shown = tasks.Snapshot{}, nil
		return consolePanelView().Layout(gtx)
	}
	t := c.task()
	// Copying the output on every frame would allocate it all over again
	// while the user scrolls.
	if v := t.Version(); c.shown != t || c.version != v {
		c.snap, c.shown, c.version = t.Snapshot(), t, v
	}
	chips := []giode.Element{}
	for _, x := range c.env.Tasks.Tasks(c.repoID()) {
		chips = append(chips, c.chip(x))
	}
	actions := []giode.Element{c.text(t)}
	if c.snap.State == tasks.Running {
		actions = append(actions, c.stop)
	} else {
		// Signing jobs do not retain a restartable command plan.
		if len(t.Steps) > 0 {
			actions = append(actions, c.again)
		}
		actions = append(actions, c.dismiss)
	}
	actions = append(actions, c.copy, c.hide)
	return c.view(chips, actions).Layout(gtx)
}
