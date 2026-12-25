package gitx

import (
	"os"
	"os/exec"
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
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@work.example")
	if _, err := run(ctx, dir, "commit", "--allow-empty", "-qm", "fix the build"); err != nil {
		t.Fatal(err)
	}
	head, err := HeadCommit(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := CreateTag(ctx, origin, "build/v1", "HEAD~1", "Build title\n\nOriginal notes"); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(origin, ".git", "tag-changes")
	if runtime.GOOS != "windows" {
		hook := filepath.Join(origin, ".git", "hooks", "post-receive")
		if err := os.WriteFile(hook, []byte("#!/bin/sh\ncat >>tag-changes\n"), 0o755); err != nil {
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
		if _, err := ReplacementObject(ctx, dir, backup, snap, snap.Commit); err == nil {
			t.Fatal("accepted the failed tag commit")
		}
		if err := VerifyPublishedTag(ctx, dir, origin, name, head); err == nil {
			t.Fatal("verified the old tag as the new commit")
		}
		object, err := ReplacementObject(ctx, dir, backup, snap, head)
		if err != nil {
			t.Fatal(err)
		}
		if err = RecreateTag(ctx, dir, origin, snap, object); err != nil {
			t.Fatal(err)
		}
		if snap.Local {
			if err = ReplaceLocalTag(ctx, dir, snap, object); err != nil {
				t.Fatal(err)
			}
		}
		if err = UnpinTag(ctx, dir, backup, snap); err != nil {
			t.Fatal(err)
		}
		after, err := SnapshotTag(ctx, dir, origin, name)
		if err != nil || after.Commit != head || after.Object != object || object == snap.Object || after.Local != snap.Local || !after.Remote {
			t.Fatalf("expected tag on %s, got %+v: %v", head, after, err)
		}
		if name == "build/v1" {
			tag, err := run(ctx, origin, "cat-file", "tag", object)
			if err != nil || !strings.Contains(tag, "\ntag build/v1\n") || !strings.HasSuffix(tag, "\n\nBuild title\n\nOriginal notes\n") {
				t.Fatalf("annotation changed: %q %v", tag, err)
			}
		} else if object != head {
			t.Fatal("lightweight tag became annotated")
		}
		if runtime.GOOS != "windows" {
			data, err := os.ReadFile(log)
			zero := strings.Repeat("0", len(snap.Object))
			want := snap.Object + " " + zero + " refs/tags/" + name + "\n" + zero + " " + object + " refs/tags/" + name + "\n"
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
	if err := RecreateTag(ctx, dir, origin, snap, snap.Commit); err == nil {
		t.Error("replaced a newer remote tag")
	}
	if _, err := SnapshotTag(ctx, dir, origin, "v1"); err == nil {
		t.Error("accepted conflicting tag")
	}
	if _, err := SnapshotTag(ctx, dir, "changed", "v2"); err == nil {
		t.Error("accepted changed origin")
	}
	local, err := SnapshotTag(ctx, origin, "", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if err := RecreateTag(ctx, origin, "", local, snap.Commit); err != nil {
		t.Fatal(err)
	}
	after, err := SnapshotTag(ctx, origin, "", "v1")
	if err != nil || after.Commit != snap.Commit || after.Commit == local.Commit {
		t.Errorf("local tag did not advance: %+v %v", after, err)
	}
}

func TestRecreateSignedTag(t *testing.T) {
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("requires ssh-keygen")
	}
	ctx, dir := t.Context(), newRepo(t)
	key := filepath.Join(t.TempDir(), "signing")
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).CombinedOutput(); err != nil {
		t.Fatalf("creating test key: %s %v", out, err)
	}
	pub, err := os.ReadFile(key + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key+".allowed", append([]byte("test@example.org "), pub...), 0o600); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := run(ctx, dir, args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	git("config", "user.name", "Test")
	git("config", "user.email", "test@example.org")
	git("config", "gpg.format", "ssh")
	git("config", "user.signingKey", key)
	git("config", "gpg.ssh.allowedSignersFile", key+".allowed")
	git("tag", "-s", "signed", "-m", "Original notes", "HEAD~1")
	snap, err := SnapshotTag(ctx, dir, "", "signed")
	if err != nil {
		t.Fatal(err)
	}
	backup, err := PinTag(ctx, dir, snap)
	if err != nil {
		t.Fatal(err)
	}
	head, err := HeadCommit(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	git("config", "user.signingKey", key+".missing")
	if _, err := ReplacementObject(ctx, dir, backup, snap, head); err == nil {
		t.Fatal("accepted an unsigned replacement")
	}
	git("config", "user.signingKey", key)
	object, err := ReplacementObject(ctx, dir, backup, snap, head)
	if err != nil {
		t.Fatal(err)
	}
	git("verify-tag", object)
	tag := git("cat-file", "tag", object)
	if !strings.HasPrefix(tag, "object "+head+"\n") || !strings.Contains(tag, "\n\nOriginal notes\n-----BEGIN SSH SIGNATURE-----") || strings.Count(tag, "BEGIN SSH SIGNATURE") != 1 {
		t.Fatalf("unexpected signed tag: %q", tag)
	}
	if current, err := SnapshotTag(ctx, dir, "", "signed"); err != nil || current != snap {
		t.Fatalf("preparation changed the original tag: %+v %v", current, err)
	}
}
