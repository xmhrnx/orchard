package gitx

import (
	"slices"
	"strings"
	"testing"
)

func TestLargestVersionsAcrossEvictions(t *testing.T) {
	const history = "tree 200 cfg\nblob 5 a\nblob 3 b c\nblob 8 d\nblob 2 b c\nblob 11 b c\nblob 10 d\nblob 9 d\n"
	want := []BlobInfo{{"b c", 11}, {"d", 10}, {"a", 5}}
	for _, limit := range []int{0, 1, 2, 3} {
		got, err := topBlobs(strings.NewReader(history), limit)
		n := limit
		if n == 0 {
			n = len(want)
		}
		if err != nil || !slices.Equal(got, want[:n]) {
			t.Fatalf("limit %d: got %v, %v", limit, got, err)
		}
	}
}
