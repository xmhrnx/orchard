package gitx

import "testing"

func TestSuggestTag(t *testing.T) {
	for _, tt := range []struct {
		name string
		tags []string
		want string
	}{
		{"numeric order", []string{"v1.2.10", "v1.2.9", "old", "v1.1.99"}, "v1.2.11"},
		{"four components", []string{"v1.4.2.7"}, "v1.4.2.8"},
		{"prefix and padding", []string{"desktop-v2.09", "desktop-v2.08"}, "desktop-v2.10"},
		{"numbered prerelease", []string{"v2.0.0-rc.1", "v2.0.0-rc.2"}, "v2.0.0-rc.3"},
		{"already released", []string{"v2.0.0-rc.1", "v2.0.0-rc.2", "v2.0.0"}, ""},
		{"ambiguous despite duplicates", []string{"v1.1.1", "v1.1.1", "1.1.1"}, ""},
		{"no pattern", []string{"stable", "nightly"}, ""},
		{"overflow", []string{"v1.1.18446744073709551615"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := SuggestTag(tt.tags); got != tt.want {
				t.Fatalf("SuggestTag(%q) = %q, want %q", tt.tags, got, tt.want)
			}
		})
	}
}
