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
		{"fixed alpha counter", []string{"v1.49.0-alpha.1", "v1.50.0-alpha.1", "v1.48.0-alpha.1", "v1.50.0-alpha.1"}, "v1.51.0-alpha.1"},
		{"fixed patch and counter", []string{"v1.49.3-beta01", "v1.50.3-beta01"}, "v1.51.3-beta01"},
		{"patch before alpha", []string{"v2.0.14-alpha.1", "v2.0.15-alpha.1", "v2.0.16-alpha.1"}, "v2.0.17-alpha.1"},
		{"counter resets", []string{"v2.0.1-rc.1", "v2.0.2-rc.1", "v2.0.3-rc.1", "v2.0.3-rc.2"}, "v2.0.4-rc.1"},
		{"minor", []string{"1.8.0", "1.9.0", "1.10.0"}, "1.11.0"},
		{"major", []string{"v1.0.0", "v2.0.0", "v3.0.0"}, "v4.0.0"},
		{"unnumbered", []string{"app/v1.09.0-beta", "app/v1.08.0-beta"}, "app/v1.10.0-beta"},
		{"single version", []string{"v1.0.0"}, "v1.0.1"},
		{"single component", []string{"release-009", "release-008"}, "release-010"},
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

func TestSuggestTagsLimitsAlternativesToRecurringPatterns(t *testing.T) {
	tags := []string{"v1.0.0-alpha.1", "v1.1.0-alpha.1", "v1.2.0-alpha.1"}
	if got := SuggestTags(tags); len(got) != 1 || got[0] != "v1.3.0-alpha.1" {
		t.Fatalf("unexpected alternative %q", got)
	}
	tags = append(tags, "v1.0.0-alpha.2", "v1.1.0-alpha.2")
	if got := SuggestTags(tags); len(got) != 2 || got[0] != "v1.3.0-alpha.1" || got[1] != "v1.2.0-alpha.2" {
		t.Fatalf("mixed release pattern %q", got)
	}
}
