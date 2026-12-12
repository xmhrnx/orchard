package history

import (
	"context"

	"orchard/internal/gitx"
	"orchard/ui/env"
)

// act runs a git action in repository id and reports the outcome.
func (p *CommitPanel) act(id, busy, success string, fn func(ctx context.Context, path string) error) {
	p.env.WS.Do(id, busy, fn, func(err error) {
		p.env.Done(success, err)
		if err == nil {
			p.changed()
		}
	})
}

func (p *CommitPanel) branchHere() {
	hash, id := p.commit.Hash, p.repo.ID
	p.prompt.Ask("New branch at "+p.commit.Short(), "Branch name", "feature/…", "", "Create & switch", func(name string) {
		p.act(id, "Branching", "Switched to "+name, func(ctx context.Context, path string) error {
			return gitx.CreateBranch(ctx, path, name, hash, true)
		})
	})
}

func (p *CommitPanel) tagHere() {
	hash, id := p.commit.Hash, p.repo.ID
	p.prompt.Ask("Tag "+p.commit.Short(), "Tag name (pushed to origin too)", "v1.2.3", "", "Create tag", func(name string) {
		pushed := false
		p.env.WS.Do(id, "Tagging", func(ctx context.Context, path string) error {
			var err error
			pushed, err = env.CreateAndPushTag(ctx, path, name, hash)
			return err
		}, func(err error) {
			p.env.Done(env.TagCreated(name, pushed), err)
			p.changed()
		})
	})
}

func (p *CommitPanel) checkout() {
	hash := p.commit.Hash
	p.act(p.repo.ID, "Checking out", "Checked out "+p.commit.Short(), func(ctx context.Context, path string) error {
		return gitx.Checkout(ctx, path, gitx.Branch{Name: hash})
	})
}

func (p *CommitPanel) cherryPick() {
	hash := p.commit.Hash
	p.act(p.repo.ID, "Cherry-picking", "Cherry-picked "+p.commit.Short(), func(ctx context.Context, path string) error {
		return gitx.CherryPick(ctx, path, hash)
	})
}

func (p *CommitPanel) revert() {
	hash := p.commit.Hash
	p.act(p.repo.ID, "Reverting", "Reverted "+p.commit.Short(), func(ctx context.Context, path string) error {
		return gitx.Revert(ctx, path, hash)
	})
}

func (p *CommitPanel) reset(mode gitx.ResetMode) {
	hash, short, id := p.commit.Hash, p.commit.Short(), p.repo.ID
	body := "The current branch will point at " + short + ". Later commits stay in the reflog; your work-tree changes are kept."
	danger := mode == gitx.ResetHard
	if danger {
		body = "The current branch will point at " + short + " and every uncommitted change will be thrown away. This can't be undone."
	}
	p.confirm.Ask("Reset to "+short+"?", body, "Reset", danger, func() {
		p.act(id, "Resetting", "Reset to "+short, func(ctx context.Context, path string) error {
			return gitx.Reset(ctx, path, hash, mode)
		})
	})
}
