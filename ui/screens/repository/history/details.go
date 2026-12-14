package history

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/ui/components"
	"orchard/ui/env"
)

// commitDetail is what the panel loads for a commit.
type commitDetail struct {
	body string
	diff []gitx.DiffLine
}

// CommitPanel shows one commit beside the history: message, author,
// hash, the patch, and what can be done with it.
type CommitPanel struct {
	env      *env.Env
	repo     *core.RepoState
	commit   gitx.Commit
	body     string
	loading  bool
	loadErr  error
	diff     *components.DiffView
	changed  func()
	menu     *giode.MenuElement
	actions  giode.Element
	close    *components.IconAction
	copyHash *components.IconAction
	prompt   *components.PromptDialog
	confirm  *components.ConfirmDialog
	message  *scroll.Scroll
}

func (p *CommitPanel) handleCopyHash() { p.env.Copy("Hash", p.commit.Hash) }

func (p *CommitPanel) resetMixed() { p.reset(gitx.ResetMixed) }

func (p *CommitPanel) resetHard() { p.reset(gitx.ResetHard) }

// NewCommitPanel creates the panel; changed runs after an action alters
// the history and closed when the user closes the panel. Create it once.
func NewCommitPanel(e *env.Env, changed, closed func()) *CommitPanel {
	p := &CommitPanel{env: e, changed: changed, diff: commitPanelDiff()}
	p.bindControls()
	p.close = commitPanelClose(func() {
		p.Clear()
		closed()
	})
	p.copyHash = p.newCopyHash()
	p.message = commitPanelMessage(func() giode.Element {
		return p.newCommitPanelText()
	})
	p.menu = p.newMenu()
	p.actions = p.menu.Trigger(commitPanelActions(func() {}))
	return p
}

// Show loads a commit into the panel.
func (p *CommitPanel) Show(r *core.RepoState, c gitx.Commit) {
	p.repo, p.commit, p.body, p.loading, p.loadErr = r, c, c.Subject, true, nil
	p.diff.SetLines(nil)
	path, hash := r.Path, c.Hash
	core.Query(p.env.WS, func(ctx context.Context) (commitDetail, error) {
		body, err := gitx.CommitBody(ctx, path, hash)
		if err != nil {
			return commitDetail{}, err
		}
		diff, err := gitx.CommitDiff(ctx, path, hash)
		return commitDetail{body: body, diff: diff}, err
	}, func(d commitDetail, err error) {
		if p.repo != r || p.commit.Hash != hash {
			return
		}
		p.loading, p.loadErr = false, err
		if err != nil {
			p.env.Fail("Loading commit", err)
			return
		}
		p.body = d.body
		p.diff.SetLines(d.diff)
	})
}

// Clear forgets the commit shown and dismisses any question about it.
func (p *CommitPanel) Clear() {
	p.commit, p.body, p.loading, p.loadErr = gitx.Commit{}, "", false, nil
	p.diff.SetLines(nil)
	p.prompt.Close()
	p.confirm.Close()
}

// Layout draws the panel.
func (p *CommitPanel) Layout(gtx giode.Context) giode.Dimensions {
	note := "No file changes in this commit"
	if p.loadErr != nil {
		note = "Couldn't load the changes"
	}
	return p.view(note).Layout(gtx)
}

func (p *CommitPanel) meta() giode.Element {
	c := p.commit
	parents := make([]string, len(c.Parents))
	for i, h := range c.Parents {
		parents[i] = h[:min(8, len(h))]
	}
	line := func(icon, text string) giode.Element {
		return metadataRow(icon, text)
	}
	return p.metaView(line, c, parents)
}
