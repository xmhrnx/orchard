//go:build integration

package gitx

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPushSetsOriginOnlyWithoutUpstream(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name     string
		upstream bool
	}{
		{name: "new branch"},
		{name: "unavailable upstream", upstream: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, dir := t.Context(), newRepo(t)
			origin := filepath.Join(t.TempDir(), "origin.git")
			if _, err := run(ctx, dir, "init", "--bare", origin); err != nil {
				t.Fatal(err)
			}
			if err := AddRemote(ctx, dir, "origin", origin); err != nil {
				t.Fatal(err)
			}
			if err := CreateBranch(ctx, dir, "topic", "", true); err != nil {
				t.Fatal(err)
			}
			if tt.upstream {
				if err := AddRemote(ctx, dir, "other", filepath.Join(t.TempDir(), "missing.git")); err != nil {
					t.Fatal(err)
				}
				for k, v := range map[string]string{"branch.topic.remote": "other", "branch.topic.merge": "refs/heads/topic"} {
					if _, err := run(ctx, dir, "config", k, v); err != nil {
						t.Fatal(err)
					}
				}
			}
			err := Push(ctx, dir, false)
			if (err != nil) != tt.upstream {
				t.Errorf("push error = %v, want failure %t", err, tt.upstream)
			}
			ref, err := run(ctx, origin, "for-each-ref", "--format=%(refname)", "refs/heads/topic")
			if err != nil {
				t.Fatal(err)
			}
			if (ref != "") == tt.upstream {
				t.Errorf("unexpected origin contents %q", ref)
			}
			remote, err := run(ctx, dir, "config", "branch.topic.remote")
			if err != nil {
				t.Fatal(err)
			}
			want := "origin"
			if tt.upstream {
				want = "other"
			}
			if strings.TrimSpace(remote) != want {
				t.Errorf("remote = %q, want %s", remote, want)
			}
		})
	}
}
