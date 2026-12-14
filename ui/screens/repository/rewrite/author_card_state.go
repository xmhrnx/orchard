package rewrite

import (
	"context"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/internal/gitx"
)

// AuthorCard rewrites an identity across history: a work email on a
// personal project, or a typo in a name.
type AuthorCard struct {
	ctx      *rewriteContext
	oldEmail *input.Input
	newName  *input.Input
	newEmail *input.Input
	run      *giode.ButtonElement
}

// NewAuthorCard creates the card. Create it once.
func NewAuthorCard(c *rewriteContext) *AuthorCard {
	a := &AuthorCard{ctx: c}
	a.bindControls()
	return a
}

// Reset clears the card for another repository.
func (a *AuthorCard) Reset() {
	for _, f := range []*input.Input{a.oldEmail, a.newName, a.newEmail} {
		f.SetText("")
	}
}

func (a *AuthorCard) confirm() {
	old, name, email := strings.TrimSpace(a.oldEmail.Text()), strings.TrimSpace(a.newName.Text()), strings.TrimSpace(a.newEmail.Text())
	if old == "" || name == "" || email == "" {
		a.ctx.env.Toasts.Show(giode.ToastWarning, "Fill in the old email, the new name and the new email")
		return
	}
	body := "Every commit authored or committed as " + old + " will show " + name + " <" + email + "> instead." + rewriteWarning
	a.ctx.guarded("Rewrite identity?", body, "Rewrite", "Rewriting authors", "Identity rewritten", func(ctx context.Context, path string) error {
		return gitx.RewriteAuthor(ctx, path, old, name, email)
	})
}

// Layout draws the card.
func (a *AuthorCard) Layout(gtx giode.Context) giode.Dimensions {
	return a.view().Layout(gtx)
}
