package project

import (
	"regexp"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/tasks"
	"orchard/ui/theme"
)

// alarming spots lines that report a problem, whichever stream they
// came on: tools print progress on stderr too, so stderr alone isn't
// a reason to show a line in red.
var alarming = regexp.MustCompile(`(?i)\b(error|errors|failed|fatal|panic)\b`)

func consoleLine(l tasks.Line) giode.Element {
	st := giode.Styles{FontFamily: theme.Mono, FontSize: 12, LineHeight: 18, Color: theme.Text}
	switch {
	case l.Info:
		st.Color = theme.Primary
	case alarming.MatchString(l.Text):
		st.Color = giode.Mix("theme.danger", "theme.text", 0.85)
	case l.Stderr:
		st.Color = theme.Muted
	}
	lineText := l.Text
	if lineText == "" {
		lineText = " "
	}
	return consoleLineView(st, lineText)
}

func stateDot(s tasks.State) giode.Element {
	switch s {
	case tasks.Running:
		return stateDotSpinner()
	case tasks.Succeeded:
		return successIcon()
	case tasks.Failed:
		return failureIcon()
	}
	return stoppedIcon()
}

func (c *ConsolePanel) chip(t *tasks.Task) giode.Element {
	return giode.Keyed("console-chip", t.ID, func() *giode.PressableElement {
		return chipPressable(t, func(s giode.PressState) giode.Element {
			bg, fg := giode.Color("transparent"), theme.Muted
			if t == c.task() {
				bg, fg = theme.Surface, theme.Text
			} else if s.Hovered {
				bg = theme.Hover
			}
			return taskLabel(bg, t, fg)
		}, func(giode.ClickEvent) {
			c.selected[c.repoID()] = t.ID
			c.list.ScrollToBottom()
		})
	})
}
