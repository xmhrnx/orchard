package components

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/ui/theme"
)

// Every repository is drawn as a tree in the manner of the app icon: a
// trunk with git branches for boughs. Its shape comes from the
// repository's ID, so it never changes; what hangs on it is the state.
//
//	leaf green tips   nothing to do
//	bare tips         no upstream
//	amber fruit       commits to push
//	clay leaves       changed files
//	rose roots        commits to pull
//	red               needs attention

// bough leaves the trunk at from and ends in a tip. Lengths are in
// tree heights, x to the right of the trunk and y up from the ground.
type bough struct {
	from, x, y float32
	// twig forks off the bough, ending this far from its tip; both zero
	// for none.
	twigX, twigY float32
}

func (b bough) forked() bool { return b.twigX != 0 || b.twigY != 0 }

// treeShape is one repository's tree.
type treeShape struct {
	height float32 // of the tallest tree
	lean   float32
	boughs []bough
	// order is which tips bear fruit first.
	order []int
}

const (
	minBoughs = 4
	maxBoughs = 6
	// maxFruit keeps one kind of fruit from filling a tree; the numbers
	// are in the list.
	maxFruit = 3
)

// growTree shapes the tree of a repository.
func growTree(id string) treeShape {
	h := fnv.New64a()
	_, _ = h.Write([]byte(id))
	seed := h.Sum64()
	r := rand.New(rand.NewPCG(seed, seed>>7)) //nolint:gosec // Shapes, not secrets.
	between := func(lo, hi float32) float32 { return lo + (hi-lo)*r.Float32() }

	n := minBoughs + r.IntN(maxBoughs-minBoughs+1)
	t := treeShape{height: between(0.74, 1), lean: between(-0.05, 0.05)}
	side := float32(1)
	if r.IntN(2) == 0 {
		side = -1
	}
	for i := range n {
		// Lower boughs reach further out, as on an old fruit tree.
		at := float32(i) / float32(n)
		from := 0.24 + 0.46*at + between(-0.03, 0.03)
		b := bough{
			from: from,
			x:    side * (0.42 - 0.24*at) * between(0.85, 1.08),
			y:    min(from+between(0.24, 0.36), 0.95),
		}
		if i < n-1 {
			// The fork turns back towards the light over the trunk.
			b.twigX, b.twigY = -side*between(0.09, 0.14), between(0.02, 0.09)
		}
		t.boughs = append(t.boughs, b)
		side = -side
	}
	t.order = r.Perm(t.tipCount())
	return t
}

// tipCount is how many tips the tree has: each bough's, its twig's, and
// the crown.
func (t treeShape) tipCount() int {
	n := len(t.boughs) + 1
	for _, b := range t.boughs {
		if b.forked() {
			n++
		}
	}
	return n
}

// treeState is what a tree shows of its repository.
type treeState struct {
	ahead, changed, behind int
	loaded, broken, busy   bool
	// local has no upstream, so there is nothing to compare it with.
	local bool
}

func treeStateOf(r *core.RepoState) treeState {
	return treeState{
		ahead: r.Status.Ahead, changed: r.Status.ChangeCount(), behind: r.Status.Behind,
		loaded: r.Loaded, broken: r.Err != nil || r.AuthFailed || r.Status.HasConflicts(), busy: r.Busy != "",
		local: r.Status.Upstream == "" && !r.Status.Detached,
	}
}

// tips gives every tip of a tree its colour, in the order draw visits
// them: bough by bough, then the crown.
func (t treeShape) tips(s treeState) []giode.Color {
	out := make([]giode.Color, t.tipCount())
	base := theme.Success
	switch {
	case s.busy:
		base = theme.Text
	case s.broken:
		base = theme.Danger
	case !s.loaded:
		base = theme.Wood
	case s.local:
		base = theme.Muted
	}
	for i := range out {
		out[i] = base
	}
	if s.busy || !s.loaded {
		return out
	}
	next := 0
	hang := func(n int, c giode.Color) {
		for range min(n, maxFruit) {
			if next == len(t.order) {
				return
			}
			out[t.order[next]] = c
			next++
		}
	}
	hang(s.ahead, theme.Accent)
	hang(s.changed, theme.Warning)
	return out
}

// treePen is how a tree is drawn: where it stands and how strongly.
type treePen struct {
	x, ground, height float32
	stroke, tip       float32
	// fade is how much of its colour a tree keeps against the sky.
	fade float64
	// roots is how far roots reach below ground; 0 puts them at the foot.
	roots float32
}

func (t treeShape) draw(p *giode.Painter, pen treePen, s treeState) {
	tint := func(c giode.Color) giode.Color {
		if pen.fade >= 1 {
			return c
		}
		return giode.Mix(string(c), "theme.background", pen.fade)
	}
	wood := theme.Wood
	if s.broken {
		wood = theme.WoodBroken
	}
	h := pen.height * t.height
	at := func(x, y float32) (float32, float32) { return pen.x + (x+t.lean*y)*h, pen.ground - y*h }

	// All the wood is one filled outline and all tips of a colour another:
	// strokes and circles would cost several times the vertices, which add
	// up with a whole orchard on screen.
	timber := p.Path()
	tips := make([][2]float32, 0, t.tipCount())
	for _, b := range t.boughs {
		x0, y0 := at(0, b.from)
		x1, y1 := at(b.x, b.y)
		// Out from the trunk, then up to the light.
		cx, cy := x1, y0+(y1-y0)*0.14
		limb(timber, x0, y0, cx, cy, x1, y1, pen.stroke*0.42, pen.stroke*0.24)
		tips = append(tips, [2]float32{x1, y1})
		if !b.forked() {
			continue
		}
		// The point of the bough's curve where the twig leaves it.
		const at, rest = 0.5, 0.5
		fx := rest*rest*x0 + 2*rest*at*cx + at*at*x1
		fy := rest*rest*y0 + 2*rest*at*cy + at*at*y1
		tx, ty := x1+b.twigX*h, y1-b.twigY*h
		limb(timber, fx, fy, tx, fy+(ty-fy)*0.35, tx, ty, pen.stroke*0.3, pen.stroke*0.2)
		tips = append(tips, [2]float32{tx, ty})
	}

	// The trunk narrows towards the crown and spreads a little at the foot.
	topX, topY := at(0, 1)
	foot, neck := pen.stroke*0.95, pen.stroke*0.3
	timber.MoveTo(pen.x-foot, pen.ground+1)
	timber.QuadTo(pen.x-foot*0.55, pen.ground-h*0.1, topX-neck, topY)
	timber.LineTo(topX+neck, topY)
	timber.QuadTo(pen.x+foot*0.55, pen.ground-h*0.1, pen.x+foot, pen.ground+1)
	timber.Close()
	timber.Fill(tint(wood))
	tips = append(tips, [2]float32{topX, topY})

	if s.behind > 0 {
		t.drawRoots(p, pen, min(s.behind, maxFruit), tint)
	}
	colors := t.tips(s)
	for i, c := range colors {
		if slices.Contains(colors[:i], c) {
			continue // Drawn with the first of its colour.
		}
		fruit := p.Path()
		for k := i; k < len(colors); k++ {
			if colors[k] == c {
				dot(fruit, tips[k][0], tips[k][1], pen.tipSize(c))
			}
		}
		fruit.Fill(tint(c))
	}
}

// limb adds a bough bending from (x0, y0) by way of (cx, cy) to (x1, y1),
// tapering from w0 to w1 either side of its middle. Every limb winds the
// same way as the trunk, so that overlaps don't cancel out.
func limb(pa *giode.CanvasPath, x0, y0, cx, cy, x1, y1, w0, w1 float32) {
	side := float32(1)
	if x1 < x0 {
		side = -1
	}
	w := (w0 + w1) / 2
	pa.MoveTo(x0, y0-side*w0)
	pa.QuadTo(cx-w, cy-side*w, x1-w1, y1)
	pa.LineTo(x1+w1, y1)
	pa.QuadTo(cx+w, cy+side*w, x0, y0+side*w0)
	pa.Close()
}

// dot adds a disc of eight curves, enough at a few dp across.
func dot(pa *giode.CanvasPath, x, y, r float32) {
	const k = 0.4142 // tan(π/8)
	const d = 0.7071 // sin(π/4)
	pa.MoveTo(x+r, y)
	pa.QuadTo(x+r, y+r*k, x+r*d, y+r*d)
	pa.QuadTo(x+r*k, y+r, x, y+r)
	pa.QuadTo(x-r*k, y+r, x-r*d, y+r*d)
	pa.QuadTo(x-r, y+r*k, x-r, y)
	pa.QuadTo(x-r, y-r*k, x-r*d, y-r*d)
	pa.QuadTo(x-r*k, y-r, x, y-r)
	pa.QuadTo(x+r*k, y-r, x+r*d, y-r*d)
	pa.QuadTo(x+r, y-r*k, x+r, y)
	pa.Close()
}

// tipSize makes fruit a little heavier than leaves.
func (pen treePen) tipSize(c giode.Color) float32 {
	if c == theme.Accent || c == theme.Warning || c == theme.Danger {
		return pen.tip * 1.35
	}
	return pen.tip
}

func (t treeShape) drawRoots(p *giode.Painter, pen treePen, n int, tint func(giode.Color) giode.Color) {
	// Middle, right, left: always balanced around the trunk.
	spread := []float32{0, 1, -1}
	if n == 2 {
		spread = []float32{0.6, -0.6}
	}
	gap := pen.tip * 3.4
	roots, ends := p.Path(), p.Path()
	for _, side := range spread[:n] {
		x, y := pen.x+side*gap, pen.ground+pen.roots
		if pen.roots > 0 {
			limb(roots, pen.x, pen.ground, x, pen.ground+pen.roots*0.35, x, y, pen.stroke*0.35, pen.stroke*0.2)
		}
		dot(ends, x, y, pen.tip*1.1)
	}
	roots.Fill(tint(giode.Mix("theme.info", "theme.background", 0.6)))
	ends.Fill(tint(theme.Info))
}

// RepoEmblem is a repository's tree on its own, for its page's header.
func RepoEmblem(r *core.RepoState) giode.Element {
	shape, state := growTree(r.ID), treeStateOf(r)
	return emblemView(func(p *giode.Painter) {
		pen := treePen{x: p.Width() / 2, ground: p.Height() - 11, height: p.Height() - 16, stroke: 2.4, tip: 2.1, fade: 1, roots: 7}
		p.Line(4, pen.ground, p.Width()-4, pen.ground, 1, theme.Hairline)
		shape.draw(p, pen, state)
	})
}

// Sapling is the drawing on an orchard with nothing in it yet.
func Sapling() giode.Element {
	shape := treeShape{height: 1, lean: 0.04, boughs: []bough{{from: 0.42, x: 0.26, y: 0.74}, {from: 0.6, x: -0.2, y: 0.86}}, order: []int{0, 1, 2}}
	return saplingView(func(p *giode.Painter) {
		pen := treePen{x: p.Width() / 2, ground: p.Height() - 8, height: p.Height() - 20, stroke: 3, tip: 4.5, fade: 1}
		p.Line(0, pen.ground, p.Width(), pen.ground, 1, theme.Hairline)
		shape.draw(p, pen, treeState{loaded: true, ahead: 1})
	})
}
