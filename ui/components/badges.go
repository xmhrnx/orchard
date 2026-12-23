package components

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/internal/gitx"
	"orchard/ui/theme"
)

// pillMaxText keeps a pill on one line; longer text ends in "…".
const pillMaxText = 220

// RefBadge labels a commit with a branch, remote branch, tag or HEAD.
func RefBadge(ref gitx.Ref) giode.Element {
	switch ref.Kind {
	case gitx.RefTag:
		return tagBadge(ref)
	case gitx.RefHead:
		return headBadge()
	case gitx.RefRemote:
		return remoteBadge(ref)
	}
	return branchBadge(ref)
}

// RunBadge reflects the last service response. A remote job may run for
// hours, so its badge must not request continuous frames.
func RunBadge(s forge.RunState) giode.Element {
	icon, fg := "circle", theme.Muted
	switch s {
	case forge.RunRunning:
		icon, fg = "play", theme.Info
	case forge.RunQueued:
		icon, fg = "history", theme.Muted
	case forge.RunWaiting:
		icon, fg = "alert", theme.Warning
	case forge.RunSucceeded:
		icon, fg = "check", theme.Success
	case forge.RunFailed:
		icon, fg = "x", theme.Danger
	case forge.RunCancelled:
		icon, fg = "stop", theme.Muted
	case forge.RunSkipped:
		icon, fg = "minus", theme.Muted
	}
	return runBadgeView(fg, icon)
}

// BranchLabel shows the checked-out branch, or the short commit when the
// head is detached.
func BranchLabel(st gitx.Status) giode.Element {
	name, icon := st.Branch, "branch"
	if st.Detached {
		name, icon = "detached "+short(st.Head), "commit"
	}
	if name == "" {
		name = "—"
	}
	return branchLabelView(icon, name)
}

func short(hash string) string {
	if len(hash) > 7 {
		return hash[:7]
	}
	return hash
}
