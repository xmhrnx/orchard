package updates

import (
	"strings"
	"testing"
)

func TestStableRelease(t *testing.T) {
	r, err := readRelease(strings.NewReader(`{"tag_name":"v1.10.0","html_url":"https://example.org/untrusted"}`))
	if err != nil || r.URL() != "https://github.com/xmhrnx/orchard/releases/tag/v1.10.0" {
		t.Fatal(r, err)
	}
	for _, tc := range []struct {
		current string
		newer   bool
	}{
		{"1.9.9", true}, {"v1.10.0-alpha.1", true}, {"1.10.0+4", false}, {"v1.10.0", false}, {"2.0.0", false}, {"", false}, {"development", false},
	} {
		if got := r.NewerThan(tc.current); got != tc.newer {
			t.Errorf("newer than %q = %t", tc.current, got)
		}
	}
	r, err = readRelease(strings.NewReader(`{"tag_name":"1.11.0"}`))
	if err != nil || !r.NewerThan("v1.10.0") || !strings.HasSuffix(r.URL(), "/1.11.0") {
		t.Fatal(r, err)
	}
}

func TestRejectUnpublishedOrInvalidRelease(t *testing.T) {
	for _, body := range []string{
		`{"tag_name":"v2.0.0","draft":true}`, `{"tag_name":"v2.0.0","prerelease":true}`,
		`{"tag_name":"v2.0.0-beta.1"}`, `{"tag_name":"v2.0.0/other"}`, `{"tag_name":"abc"}`, `{}`, `{"tag_name":"v2.0.0"}junk`,
		`{"tag_name":"v2.0.0","body":"` + strings.Repeat("a", 1<<20) + `"}`,
	} {
		if _, err := readRelease(strings.NewReader(body)); err == nil {
			t.Errorf("accepted %.80s", body)
		}
	}
}
