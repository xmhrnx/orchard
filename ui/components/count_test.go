package components

import "testing"

func TestCount(t *testing.T) {
	for n, want := range map[int]string{0: "0", 980: "980", 1000: "1k", 1234: "1.2k", 34_600: "35k", 2_000_000: "2M", 1_540_000: "1.5M"} {
		if got := Count(n); got != want {
			t.Errorf("Count(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestSize(t *testing.T) {
	for n, want := range map[int64]string{512: "512 B", 820 << 10: "820 KB", 1 << 20: "1 MB", 14_540 << 10: "14.2 MB", 1_153_434 << 10: "1.1 GB"} {
		if got := Size(n); got != want {
			t.Errorf("Size(%d) = %q, want %q", n, got, want)
		}
	}
}
