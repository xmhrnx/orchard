package rewrite

import (
	"context"
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/internal/gitx"
	"orchard/ui/env"
)

// ScrubSecretsCard replaces leaked passwords and keys everywhere in
// history with ***REMOVED***.
type ScrubSecretsCard struct {
	ctx     *rewriteContext
	secrets *input.Input
	run     *giode.ButtonElement
}

// NewScrubSecretsCard creates the card. Create it once.
func NewScrubSecretsCard(c *rewriteContext) *ScrubSecretsCard {
	s := &ScrubSecretsCard{ctx: c}
	s.bindControls()
	return s
}

// Reset clears the card for another repository.
func (s *ScrubSecretsCard) Reset() { s.secrets.SetText("") }

func (s *ScrubSecretsCard) confirm() {
	var secrets []string
	for _, l := range strings.Split(s.secrets.Text(), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			secrets = append(secrets, l)
		}
	}
	if len(secrets) == 0 {
		s.ctx.env.Toasts.Show(giode.ToastWarning, "Enter the text to scrub, one per line")
		return
	}
	body := fmt.Sprintf("%d strings will be replaced with ***REMOVED*** in every file of every commit.", len(secrets)) +
		" Rotate the leaked credentials too: anyone who cloned before still has them." + rewriteWarning
	s.ctx.guarded("Scrub secrets from history?", body, "Scrub", "Scrubbing", "Secrets scrubbed", func(ctx context.Context, path string) error {
		return gitx.ReplaceText(ctx, path, secrets)
	})
}

// Layout draws the card.
func (s *ScrubSecretsCard) Layout(gtx giode.Context) giode.Dimensions {
	s.run.Disabled(!env.HasFilterRepo())
	return s.view().Layout(gtx)
}
