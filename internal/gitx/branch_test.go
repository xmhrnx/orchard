//go:build integration

package gitx

import (
	"slices"
	"testing"
)

func TestPruneMergedBranches(t *testing.T) {
	t.Parallel()
	ctx, dir := t.Context(), newRepo(t)
	for _, name := range []string{"topic/one", "topic/two", "develop", "current"} {
		if err := CreateBranch(ctx, dir, name, "", name == "current"); err != nil {
			t.Fatal(err)
		}
	}
	gone, err := PruneMergedBranches(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(gone)
	if !slices.Equal(gone, []string{"topic/one", "topic/two"}) {
		t.Errorf("pruned %q", gone)
	}
	left, err := Branches(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, b := range left {
		names = append(names, b.Name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"current", "develop", "main"}) {
		t.Errorf("remaining %q", names)
	}
}
