package pull

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/forge"
	"orchard/ui/env"
)

func (v *View) confirmBulk(merge bool) {
	var numbers []int
	for _, p := range v.pulls {
		if v.sel.Has(prKey(p.Number)) {
			numbers = append(numbers, p.Number)
		}
	}
	verb, body := "Close", "They will be closed without merging. They can be reopened on the website."
	if merge {
		verb, body = "Merge", "Each will be merged into its target branch with the service's default merge method."
	}
	acc, slug := v.account, v.slug
	v.confirm.Ask(fmt.Sprintf("%s %d requests?", verb, len(numbers)), body, verb, !merge, func() {
		v.sel.Clear()
		v.apply(acc, slug, numbers, merge)
	})
}

// apply closes or merges requests of the repository slug a few at a
// time.
func (v *View) apply(acc forge.Account, slug string, numbers []int, merge bool) {
	verb := "Closed"
	if merge {
		verb = "Merged"
	}
	env.ForgeBulk(v.env, acc, numbers, func(n int) string { return fmt.Sprintf("#%d", n) },
		func(ctx context.Context, c forge.Client, n int) error {
			if merge {
				return c.MergePullRequest(ctx, slug, n)
			}
			return c.ClosePullRequest(ctx, slug, n)
		}, func(ok int, err error) {
			if ok > 0 {
				v.env.Toasts.Show(giode.ToastSuccess, fmt.Sprintf("%s %d requests", verb, ok))
			}
			v.env.Fail("Some requests failed", err)
			v.load()
		})
}
