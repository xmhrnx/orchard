package components

import (
	"slices"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/ui/theme"
)

func TestTreeKeepsItsShape(t *testing.T) {
	a, b := growTree("one"), growTree("one")
	if !slices.Equal(a.boughs, b.boughs) || a.height != b.height {
		t.Fatal("the same repository grew two different trees")
	}
	if slices.Equal(a.boughs, growTree("two").boughs) {
		t.Fatal("two repositories grew the same tree")
	}
}

func TestTipsShowWhatIsPending(t *testing.T) {
	shape := growTree("one")
	count := func(s treeState, want giode.Color) int {
		n := 0
		for _, c := range shape.tips(s) {
			if c == want {
				n++
			}
		}
		return n
	}
	clean := treeState{loaded: true}
	if got := count(clean, theme.Success); got != shape.tipCount() {
		t.Fatalf("clean tree has %d green tips of %d", got, shape.tipCount())
	}
	if got := count(treeState{loaded: true, ahead: 2, changed: 1}, theme.Accent); got != 2 {
		t.Fatalf("2 commits to push show as %d", got)
	}
	if got := count(treeState{loaded: true, changed: 500}, theme.Warning); got != maxFruit {
		t.Fatalf("many changes show as %d tips, want at most %d", got, maxFruit)
	}
	if got := count(treeState{loaded: true, broken: true}, theme.Danger); got != shape.tipCount() {
		t.Fatalf("broken tree has %d red tips", got)
	}
}

func TestFitTrees(t *testing.T) {
	for _, z := range []treelineSize{tallTrees, lowTrees} {
		for _, n := range []int{0, 1, 13, 400} {
			for _, width := range []int{0, 10, 300, 980, 2560} {
				count, slot := z.fitTrees(n, width)
				if count > n || (count > 0 && (slot < z.minSlot || slot > z.maxSlot || count*slot > width)) {
					t.Errorf("fitTrees(%d, %d) = %d trees of %d", n, width, count, slot)
				}
			}
		}
	}
}

func TestMostRelevantKeepsCurrentAndOrder(t *testing.T) {
	var repos []*core.RepoState
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		r := &core.RepoState{}
		r.ID = id
		repos = append(repos, r)
	}
	line := NewLowTreeline(nil, nil, func() string { return "e" })
	line.lit = func(r *core.RepoState) bool { return r.ID == "c" }
	var ids []string
	for _, r := range line.mostRelevant(repos, 3) {
		ids = append(ids, r.ID)
	}
	if got := strings.Join(ids, ""); got != "ace" {
		t.Fatalf("kept %s, want ace", got)
	}
}

func TestTreeHint(t *testing.T) {
	r := &core.RepoState{Loaded: true, Status: gitx.Status{Branch: "main", Upstream: "origin/main", Behind: 2, Ahead: 1}}
	r.Name = "atlas"
	if got := treeHint(r); got != "atlas · main · 2 to pull · 1 to push" {
		t.Fatalf("hint %q", got)
	}
	r.Status.Behind, r.Status.Ahead = 0, 0
	if got := treeHint(r); got != "atlas · main · nothing to do" {
		t.Fatalf("hint %q", got)
	}
}
