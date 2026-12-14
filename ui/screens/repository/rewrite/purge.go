package rewrite

import (
	"context"
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/ui/components"
)

// PurgePathsCard removes files and folders from every commit: for a
// committed .env, a build folder, or a huge asset.
type PurgePathsCard struct {
	ctx     *rewriteContext
	paths   *input.Input
	largest []gitx.BlobInfo
	sel     *components.Selection
	finding bool
	find    *giode.ButtonElement
	run     *giode.ButtonElement
}

// NewPurgePathsCard creates the card. Create it once.
func NewPurgePathsCard(c *rewriteContext) *PurgePathsCard {
	p := &PurgePathsCard{ctx: c, sel: components.NewSelection()}
	p.bindControls()
	return p
}

// Reset clears the card for another repository.
func (p *PurgePathsCard) Reset() {
	p.paths.SetText("")
	p.largest = nil
	p.sel.Clear()
}

func (p *PurgePathsCard) findLargest() {
	p.finding = true
	path := p.ctx.repo.Path
	core.Query(p.ctx.env.WS, func(ctx context.Context) ([]gitx.BlobInfo, error) {
		return gitx.LargestFiles(ctx, path, 12)
	}, func(blobs []gitx.BlobInfo, err error) {
		p.finding = false
		p.ctx.env.Fail("Scanning history", err)
		p.largest = blobs
	})
}

func (p *PurgePathsCard) targets() []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range strings.Split(p.paths.Text(), "\n") {
		if l = strings.TrimSpace(l); l != "" && !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	for _, k := range p.sel.Keys() {
		if !seen[k] {
			out = append(out, k)
		}
	}
	return out
}

func (p *PurgePathsCard) confirm() {
	targets := p.targets()
	if len(targets) == 0 {
		p.ctx.env.Toasts.Show(giode.ToastWarning, "List at least one path to remove")
		return
	}
	body := fmt.Sprintf("%s will be erased from every commit on every branch and tag.", strings.Join(targets, ", ")) + rewriteWarning
	p.ctx.guarded("Remove from history?", body, "Rewrite history", "Rewriting history", "History rewritten", func(ctx context.Context, path string) error {
		return gitx.RemovePathsFromHistory(ctx, path, targets)
	})
}

// Layout draws the card.
func (p *PurgePathsCard) Layout(gtx giode.Context) giode.Dimensions {
	return p.view().Layout(gtx)
}

func (p *PurgePathsCard) largestList() giode.Element {
	if p.finding {
		return scanningFiles()
	}
	if len(p.largest) == 0 {
		return noLargeFiles()
	}
	rows := []giode.Element{largeFilesHeading()}
	for _, b := range p.largest {
		rows = append(rows, p.selectRow(b, func() giode.Element {
			return largeFileRow(b)
		}))
	}
	return largeFileList(rows)
}
