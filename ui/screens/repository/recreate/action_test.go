package recreate

import (
	"strings"
	"testing"

	"orchard/internal/core"
	"orchard/internal/forge"
	"orchard/internal/gitx"
)

func TestConfirmation(t *testing.T) {
	p := core.Recreation{Target: "abcdef0123456789", Tag: gitx.TagSnapshot{Name: "v1.2.3", Object: "annotated", Commit: "1234567890abcdef", Remote: true}}
	title, body := confirmation(p)
	if title != "Recreate tag and release?" || !strings.Contains(body, "Publish a new release") || !strings.Contains(body, "tag annotation") || !strings.Contains(body, "HEAD abcdef0123") || strings.Contains(body, "1234567890") {
		t.Error(body)
	}
	p.Release = forge.Release{ID: "1", Name: "First release", Assets: []forge.ReleaseAsset{{Name: "build.zip"}}}
	_, body = confirmation(p)
	for _, s := range []string{"v1.2.3", "First release", "1 attached file", "will be lost"} {
		if !strings.Contains(body, s) {
			t.Error(body)
		}
	}
}
