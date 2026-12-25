package gitx

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// TagSnapshot identifies the exact tag object, including its original
// annotation and signature, for preflight checks and recovery.
type TagSnapshot struct {
	Name, Object, Commit string
	Local, Remote        bool
}

// SnapshotTag refuses ambiguous targets and mismatched fetch/push remotes.
func SnapshotTag(ctx context.Context, dir, origin, name string) (TagSnapshot, error) {
	t := TagSnapshot{Name: name}
	ref := "refs/tags/" + name
	if _, err := run(ctx, dir, "check-ref-format", ref); err != nil {
		return t, err
	}
	local, err := run(ctx, dir, "for-each-ref", "--format=%(refname) %(objectname) %(*objectname) %(symref)", ref)
	if err != nil {
		return t, err
	}
	for line := range strings.Lines(local) {
		f := strings.Fields(line)
		if len(f) < 2 || f[0] != ref {
			continue
		}
		if strings.HasPrefix(f[len(f)-1], "refs/") {
			return t, errors.New("cannot recreate a symbolic tag")
		}
		t.Local = true
		t.Object, t.Commit = f[1], f[len(f)-1]
	}
	if origin != "" {
		if err := checkOrigin(ctx, dir, origin); err != nil {
			return t, err
		}
		r, err := originTag(ctx, dir, name)
		if err != nil {
			return t, err
		}
		if r.Name != "" {
			if t.Local && r.Object != t.Object {
				return t, errors.New("local and origin tags differ. Resolve the difference before recreating")
			}
			t.Remote = true
			t.Object, t.Commit = r.Object, r.Commit
		}
	}
	if !t.Local && !t.Remote {
		return t, errors.New("tag no longer exists")
	}
	return t, nil
}

func originTag(ctx context.Context, dir, name string) (RemoteTag, error) {
	ref := "refs/tags/" + name
	out, err := run(ctx, dir, "ls-remote", "--tags", "origin", ref, ref+"^{}")
	if err != nil {
		return RemoteTag{}, err
	}
	for _, r := range parseRemoteTags(out) {
		if r.Name == name {
			return r, nil
		}
	}
	return RemoteTag{}, nil
}

// VerifyPublishedTag checks the peeled commit on origin before publishing.
// Release APIs can ignore the requested target when the tag already exists.
func VerifyPublishedTag(ctx context.Context, dir, origin, name, commit string) error {
	if err := checkOrigin(ctx, dir, origin); err != nil {
		return err
	}
	tag, err := originTag(ctx, dir, name)
	if err != nil {
		return err
	}
	if tag.Commit != commit {
		return fmt.Errorf("origin did not confirm %s at %s", name, commit)
	}
	return nil
}

func checkOrigin(ctx context.Context, dir, origin string) error {
	for _, flags := range [][]string{{"--all"}, {"--push", "--all"}} {
		args := append([]string{"remote", "get-url"}, flags...)
		url, err := run(ctx, dir, append(args, "origin")...)
		if err != nil || strings.TrimSpace(url) != origin {
			return errors.New("origin changed or has different fetch and push URLs. Check the remote before recreating")
		}
	}
	return nil
}

// PinTag keeps a remote-only object reachable even if the second push
// fails or Orchard exits between deletion and restoration.
func PinTag(ctx context.Context, dir string, t TagSnapshot) (string, error) {
	if !t.Local {
		if _, err := run(ctx, dir, "fetch", "--no-tags", "--no-write-fetch-head", "origin", "refs/tags/"+t.Name); err != nil {
			return "", err
		}
	}
	backup := fmt.Sprintf("refs/orchard/recreate/%s-%d", t.Object, time.Now().UnixNano())
	_, err := run(ctx, dir, "update-ref", backup, t.Object, "")
	return backup, err
}

// UnpinTag drops the backup ref PinTag made.
func UnpinTag(ctx context.Context, dir, backup string, t TagSnapshot) error {
	_, err := run(ctx, dir, "update-ref", "-d", backup, t.Object)
	return err
}

// ReplaceLocalTag advances only the local copy the user confirmed.
func ReplaceLocalTag(ctx context.Context, dir string, t TagSnapshot, object string) error {
	_, err := run(ctx, dir, "update-ref", "--no-deref", "refs/tags/"+t.Name, object, t.Object)
	if err != nil {
		return fmt.Errorf("updating local tag: %w", err)
	}
	return nil
}

// RecreateTag emits separate delete and create events on origin so a
// tag-triggered build runs again. Neither push can overwrite a competing tag.
func RecreateTag(ctx context.Context, dir, origin string, t TagSnapshot, object string) error {
	if !t.Remote && origin == "" {
		return ReplaceLocalTag(ctx, dir, t, object)
	}
	if err := checkOrigin(ctx, dir, origin); err != nil {
		return err
	}
	ref := "refs/tags/" + t.Name
	push := func(ctx context.Context, expected, value string) error {
		_, err := run(ctx, dir, "push", "--no-follow-tags", "--force-with-lease="+ref+":"+expected, "origin", value+":"+ref)
		return err
	}
	if !t.Remote {
		// A local-only tag must reach origin before the release is created.
		return push(ctx, "", object)
	}
	if err := push(ctx, t.Object, ""); err != nil {
		return fmt.Errorf("deleting tag on origin: %w", err)
	}
	// Once deletion succeeds finish the pair even if the original task expires.
	recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()
	if err := push(recovery, "", object); err != nil {
		if retry := push(recovery, "", object); retry != nil {
			return fmt.Errorf("publishing %s: %w", t.Name, retry)
		}
	}
	return nil
}
