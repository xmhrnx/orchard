package components

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/tooltip"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

	"orchard/internal/core"
	"orchard/ui/theme"
)

// Treeline is the whole orchard on one horizon: a tree per repository
// showing its state, which opens the repository when clicked.
type Treeline struct {
	size  treelineSize
	scope string
	repos func() []*core.RepoState
	open  func(id string)
	// lit reports whether a tree is drawn at full strength.
	lit func(*core.RepoState) bool
	// current is the repository on screen, if any.
	current func() string
}

// treelineSize is the geometry of a treeline, in dp.
type treelineSize struct {
	height, ground    int
	minSlot, maxSlot  int
	margin            int
	stroke, tip       float32
	roots             float32
	names             bool
	namesFrom, namesY int
}

var (
	tallTrees = treelineSize{
		height: 190, ground: 140, minSlot: 22, maxSlot: 128, margin: 24,
		stroke: 3.4, tip: 3.1, roots: 13, names: true, namesFrom: 62, namesY: 170,
	}
	lowTrees = treelineSize{height: 52, ground: 52, minSlot: 18, maxSlot: 38, margin: 6, stroke: 1.9, tip: 1.6}
)

// NewTreeline returns the tall orchard over the repository list. lit
// picks the trees that stand out. Create it once.
func NewTreeline(repos func() []*core.RepoState, open func(string), lit func(*core.RepoState) bool) *Treeline {
	return &Treeline{size: tallTrees, scope: "tree", repos: repos, open: open, lit: lit, current: func() string { return "" }}
}

// NewLowTreeline returns the small one in the top bar, standing on the
// bar's lower edge, for moving between repositories. Create it once.
func NewLowTreeline(repos func() []*core.RepoState, open func(string), current func() string) *Treeline {
	return &Treeline{size: lowTrees, scope: "low-tree", repos: repos, open: open, current: current, lit: func(*core.RepoState) bool { return true }}
}

// fitTrees returns how many of n trees fit in width and how wide each
// one's place is.
func (z treelineSize) fitTrees(n, width int) (count, slot int) {
	width -= 2 * z.margin
	if n <= 0 || width < z.minSlot {
		return 0, 0
	}
	count = min(n, width/z.minSlot)
	return count, min(width/count, z.maxSlot)
}

// Layout draws the trees that fit, those lit first when some don't.
func (t *Treeline) Layout(gtx giode.Context) giode.Dimensions {
	width := int(float32(gtx.Constraints.Max.X) / gtx.Metric.PxPerDp)
	repos := t.repos()
	count, slot := t.size.fitTrees(len(repos), width)
	if count < len(repos) {
		repos = t.mostRelevant(repos, count)
	}
	els := make([]giode.Element, 0, count+2)
	els = append(els, t.ground())
	for _, r := range repos {
		els = append(els, t.slot(r, slot))
	}
	els = append(els, t.ground())
	return treelineView(els).Layout(gtx)
}

// mostRelevant keeps the current repository and the lit ones, in order.
func (t *Treeline) mostRelevant(repos []*core.RepoState, count int) []*core.RepoState {
	keep := make(map[string]bool, count)
	pick := func(want func(*core.RepoState) bool) {
		for _, r := range repos {
			if len(keep) < count && want(r) {
				keep[r.ID] = true
			}
		}
	}
	current := t.current()
	pick(func(r *core.RepoState) bool { return r.ID == current })
	pick(t.lit)
	pick(func(*core.RepoState) bool { return true })
	out := make([]*core.RepoState, 0, count)
	for _, r := range repos {
		if keep[r.ID] {
			out = append(out, r)
		}
	}
	return out
}

// ground is the horizon beside the trees.
func (t *Treeline) ground() giode.Element {
	return groundView(t.size.height, func(p *giode.Painter) { t.size.drawGround(p) })
}

func (z treelineSize) drawGround(p *giode.Painter) {
	y := float32(z.ground)
	p.Rect(0, 0, p.Width(), y, 0, theme.Canvas)
	if below := p.Height() - y; below > 1 {
		p.Rect(0, y, p.Width(), below, 0, theme.Ground)
	}
	if y < p.Height() {
		p.Rect(0, y, p.Width(), 1, 0, theme.Hairline)
	}
}

func groundHeight(dp int) properties.Height { return properties.Height(dp) }

func slotWidth(dp int) properties.Width { return properties.Width(dp) }

// treeSlot is one tree's place on the line.
type treeSlot struct {
	line  *Treeline
	repo  *core.RepoState
	shape treeShape
	width int
	tip   *tooltip.Tooltip
	hint  string
}

func (t *Treeline) slot(r *core.RepoState, width int) *treeSlot {
	s := giode.Keyed(t.scope, r.ID, func() *treeSlot {
		s := &treeSlot{line: t, shape: growTree(r.ID)}
		s.tip = giode.Tooltip(s.newPress(r.Name), r.Name)
		return s
	})
	s.repo, s.width = r, width
	return s
}

func (t *treeSlot) handleOpen(giode.ClickEvent) { t.line.open(t.repo.ID) }

// Layout draws the tree.
func (t *treeSlot) Layout(gtx giode.Context) giode.Dimensions {
	if hint := treeHint(t.repo); hint != t.hint {
		t.hint = hint
		t.tip.SetContent(hint)
	}
	return t.tip.Layout(gtx)
}

func (t *treeSlot) content(ps giode.PressState) giode.Element {
	z, state := t.line.size, treeStateOf(t.repo)
	active := t.repo.ID == t.line.current()
	over := ps.Hovered || ps.Focused
	fade := 1.0
	switch {
	case over || active:
	case !t.line.lit(t.repo):
		fade = 0.22
	case t.line.current() != "":
		fade = 0.6
	}
	return t.canvas(t.width, z.height, func(p *giode.Painter) {
		z.drawGround(p)
		w := p.Width()
		tallest := min(float32(z.ground)-10, w*1.12)
		t.shape.draw(p, treePen{
			x: w / 2, ground: float32(z.ground), height: tallest, stroke: z.stroke * min(1, 0.6+w/180), tip: z.tip * min(1, 0.6+w/180), fade: fade, roots: z.roots,
		}, state)
		if active {
			p.Rect(w/2-w*0.36, float32(z.ground)-2, w*0.72, 2, 1, theme.Text)
		}
		if z.names && t.width >= z.namesFrom {
			color := theme.Muted
			if over {
				color = theme.Text
			} else if fade < 1 {
				color = theme.Faint
			}
			st := theme.Ellipsis(giode.Styles{FontSize: 12, Color: color})
			st.MaxWidth = properties.MaxWidth(t.width - 10)
			p.Text(w/2, float32(z.namesY), t.repo.Name, giode.TextAnchorCenter, st)
		}
	})
}

// treeHint puts what a tree shows into words.
func treeHint(r *core.RepoState) string {
	parts := []string{r.Name}
	if r.Status.Branch != "" {
		parts = append(parts, r.Status.Branch)
	}
	st := r.Status
	switch {
	case r.Busy != "":
		return strings.Join(append(parts, r.Busy+"…"), " · ")
	case r.AuthFailed:
		parts = append(parts, "needs sign-in")
	case r.Err != nil:
		parts = append(parts, "needs attention")
	case !r.Loaded:
		return strings.Join(append(parts, "reading…"), " · ")
	}
	state := len(parts)
	if st.HasConflicts() {
		parts = append(parts, "has conflicts")
	}
	if st.Behind > 0 {
		parts = append(parts, fmt.Sprintf("%d to pull", st.Behind))
	}
	if st.Ahead > 0 {
		parts = append(parts, fmt.Sprintf("%d to push", st.Ahead))
	}
	if n := st.ChangeCount(); n > 0 {
		parts = append(parts, fmt.Sprintf("%d changed", n))
	}
	if st.Upstream == "" && !st.Detached && r.Err == nil {
		parts = append(parts, "no upstream")
	}
	if len(parts) == state && r.Err == nil && !r.AuthFailed {
		parts = append(parts, "nothing to do")
	}
	return strings.Join(parts, " · ")
}
