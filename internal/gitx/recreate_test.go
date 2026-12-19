package gitx

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRecreateTag(t *testing.T) {
	ctx := t.Context()
	origin := newRepo(t)
	dir := filepath.Join(t.TempDir(), "clone")
	if err := Clone(ctx, CloneOptions{URL: origin, Dest: dir}, nil); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@work.example")
	if err := CreateTag(ctx, origin, "build/v1", "HEAD~1", "Build title\n\nOriginal notes"); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(origin, ".git", "tag-changes")
	if runtime.GOOS != "windows" {
		hook := filepath.Join(origin, ".git", "hooks", "post-receive")
		if err := os.WriteFile(hook, []byte("#!/bin/sh\ncat >>tag-changes\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"v1", "build/v1"} {
		snap, err := SnapshotTag(ctx, dir, origin, name)
		if err != nil {
			t.Fatal(err)
		}
		if !snap.Remote || snap.Local != (name == "v1") || (snap.Object == snap.Commit) != (name == "v1") {
			t.Fatalf("bad snapshot: %+v", snap)
		}
		backup, err := PinTag(ctx, dir, snap)
		if err != nil {
			t.Fatal(err)
		}
		if err = RecreateTag(ctx, dir, origin, snap); err != nil {
			t.Fatal(err)
		}
		if err = UnpinTag(ctx, dir, backup, snap); err != nil {
			t.Fatal(err)
		}
		after, err := SnapshotTag(ctx, dir, origin, name)
		if err != nil || after != snap {
			t.Fatalf("changed object %v: %v", after, err)
		}
		if runtime.GOOS != "windows" {
			data, err := os.ReadFile(log)
			zero := strings.Repeat("0", len(snap.Object))
			want := snap.Object + " " + zero + " refs/tags/" + name + "\n" + zero + " " + snap.Object + " refs/tags/" + name + "\n"
			if err != nil || !strings.Contains(string(data), want) {
				t.Fatalf("no delete and create events: %s %v", data, err)
			}
		}
	}
}

func TestRecreationGuards(t *testing.T) {
	ctx := t.Context()
	origin := newRepo(t)
	dir := filepath.Join(t.TempDir(), "clone")
	if err := Clone(ctx, CloneOptions{URL: origin, Dest: dir}, nil); err != nil {
		t.Fatal(err)
	}
	snap, err := SnapshotTag(ctx, dir, origin, "v1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := run(ctx, origin, "tag", "-f", "v1", "HEAD~1"); err != nil {
		t.Fatal(err)
	}
	if err := RecreateTag(ctx, dir, origin, snap); err == nil {
		t.Error("replaced a newer remote tag")
	}
	if _, err := SnapshotTag(ctx, dir, origin, "v1"); err == nil {
		t.Error("accepted conflicting tag")
	}
	if _, err := SnapshotTag(ctx, dir, "changed", "v2"); err == nil {
		t.Error("accepted changed origin")
	}
	local, err := SnapshotTag(ctx, origin, "", "v2")
	if err != nil {
		t.Fatal(err)
	}
	if err := RecreateTag(ctx, origin, "", local); err != nil {
		t.Fatal(err)
	}
	if !hasTag(t, origin, "v2") {
		t.Error("local tag missing")
	}
}
