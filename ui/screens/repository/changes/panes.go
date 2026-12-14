package changes

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
)

func (v *View) commitBox() giode.Element {
	st := v.repo().Status
	hint := fmt.Sprintf("%d staged", len(st.Staged))
	if len(st.Staged) == 0 {
		hint = "nothing staged: commit will include every change"
	}
	return v.commitBoxView(hint)
}

func (v *View) diffPane() giode.Element {
	if v.selected == nil {
		return diffPanePickAFile()
	}
	c := v.selected.change
	buttons := []giode.Element{v.stageOne, v.discardOne}
	if v.selected.staged {
		buttons = []giode.Element{v.unstageOne}
	}
	head := append([]giode.Element{
		diffPaneBox(c),
	}, buttons...)
	return v.diffPaneView(head)
}

func (v *View) fileLists() giode.Element {
	st := v.repo().Status
	var staged, unstaged []giode.Element
	for _, c := range st.Staged {
		staged = append(staged, v.fileRow(c, true))
	}
	for _, list := range [][]gitx.FileChange{st.Conflicted, st.Unstaged, st.Untracked} {
		for _, c := range list {
			unstaged = append(unstaged, v.fileRow(c, false))
		}
	}
	return v.fileListsView(staged, unstaged)
}

func (v *View) fileRow(c gitx.FileChange, staged bool) giode.Element {
	key := fmt.Sprintf("%v:%s", staged, c.Path)
	return giode.Keyed("change-row", key, func() *giode.PressableElement {
		return fileRowPressable(c, func(s giode.PressState) giode.Element {
			on := v.selected != nil && v.selected.staged == staged && v.selected.change.Path == c.Path
			return fileRowChangeRow(c, on, s)
		}, func(giode.ClickEvent) { v.show(c, staged) }, func(giode.ClickEvent) {
			if staged {
				v.unstage([]string{c.Path})
			} else {
				v.stage([]string{c.Path})
			}
		})
	})
}
