package shell

import (
	"testing"

	"orchard/internal/core"
)

func TestVisiblePinsFitTheBar(t *testing.T) {
	var repos []*core.RepoState
	for i := range 6 {
		r := &core.RepoState{}
		r.Pinned = i%2 == 0
		repos = append(repos, r)
	}
	for width, want := range map[int]int{-40: 0, 0: 0, pinSlot: 1, pinSlot*2 + 10: 2, 5000: 3} {
		if got := len(visiblePins(repos, width)); got != want {
			t.Errorf("%d dp shows %d pins, want %d", width, got, want)
		}
	}
}
