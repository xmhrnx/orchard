package changes

import (
	"context"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/gitx"
)

func (v *View) doCommit(push bool) {
	r := v.repo()
	if r.Busy != "" || !r.Loaded || r.Status.SummaryOnly() {
		return
	}
	msg := v.message.Text()
	amend := v.amend.Checked()
	if msg == "" && !amend {
		v.env.Toasts.Show(giode.ToastWarning, "Write a commit message first")
		v.message.Focus()
		return
	}
	stageAll := len(r.Status.Staged) == 0
	selection := v.selected
	v.env.WS.Do(r.ID, "Committing", func(ctx context.Context, path string) error {
		if stageAll {
			if err := gitx.Stage(ctx, path); err != nil {
				return err
			}
		}
		opts := gitx.CommitOptions{Message: msg, Amend: amend}
		if amend && msg == "" {
			body, err := gitx.CommitBody(ctx, path, "HEAD")
			if err != nil {
				return err
			}
			opts.Message = body
		}
		if err := gitx.CreateCommit(ctx, path, opts); err != nil {
			return err
		}
		if push {
			return gitx.Push(ctx, path, amend)
		}
		return nil
	}, func(err error) {
		success := "Committed"
		if push {
			success = "Committed and pushed"
		}
		v.env.Done(success, err)
		if err != nil || v.repo() != r {
			return
		}
		// A commit can finish after the next draft was started.
		if v.message.Text() == msg && v.amend.Checked() == amend {
			v.message.SetText("")
			v.amend.SetChecked(false)
		}
		if v.selected == selection {
			v.selected, v.lines = nil, nil
			v.diff.SetLines(nil)
		}
	})
}
