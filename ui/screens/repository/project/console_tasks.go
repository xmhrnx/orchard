package project

import (
	"strings"
	"time"

	"orchard/internal/tasks"
	"orchard/ui/components"
)

// copyOutput puts the shown task's whole output on the clipboard, to
// paste into an issue or a chat.
func (c *ConsolePanel) copyOutput() {
	t := c.task()
	if t == nil {
		return
	}
	lines := t.Snapshot().Lines
	text := make([]string, len(lines))
	for i, l := range lines {
		text[i] = l.Text
	}
	c.env.Copy("Output", strings.Join(text, "\n"))
}

// Show reopens the console, when the user asks for it.
func (c *ConsolePanel) Show() { c.hidden[c.repoID()] = false }

// Visible reports whether the console has anything to show and isn't
// hidden.
func (c *ConsolePanel) Visible() bool {
	return len(c.env.Tasks.Tasks(c.repoID())) > 0 && !c.hidden[c.repoID()]
}

// task is the task shown: the chosen one, else the newest.
func (c *ConsolePanel) task() *tasks.Task {
	list := c.env.Tasks.Tasks(c.repoID())
	if len(list) == 0 {
		return nil
	}
	want := c.selected[c.repoID()]
	for _, t := range list {
		if t.ID == want {
			return t
		}
	}
	return list[len(list)-1]
}

// follow switches to a task as soon as it starts, and reopens the
// console for it.
func (c *ConsolePanel) follow() {
	id := c.repoID()
	list := c.env.Tasks.Tasks(id)
	if len(list) == 0 {
		return
	}
	if newest := list[len(list)-1].ID; newest > c.newest[id] {
		c.newest[id], c.selected[id], c.hidden[id] = newest, newest, false
		c.list.ScrollToBottom()
	}
}

func (c *ConsolePanel) rerun() {
	t := c.task()
	if t == nil || len(t.Steps) == 0 {
		return
	}
	c.env.Tasks.Start(t.RepoID, t.Dir, t.Kind, t.Title, t.Steps)
}

func (c *ConsolePanel) summary(t *tasks.Task) string {
	end := c.snap.Ended
	if end.IsZero() {
		end = time.Now()
	}
	return c.snap.State.Title() + " · " + components.Duration(end.Sub(t.Started))
}
