package gitx

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// TagSnapshot identifies the exact tag object, including its original
// annotation and signature. A later build must use the same commit.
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
		out, err := run(ctx, dir, "ls-remote", "--tags", "origin", ref, ref+"^{}")
		if err != nil {
			return t, err
		}
		for _, r := range parseRemoteTags(out) {
			if r.Name != name {
				continue
			}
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

func UnpinTag(ctx context.Context, dir, backup string, t TagSnapshot) error {
	_, err := run(ctx, dir, "update-ref", "-d", backup, t.Object)
	return err
}

// RecreateTag emits a real delete then create, not a no-op push of an
// unchanged ref. Both writes use compare-and-swap, including the expected
// absence on recreation. An identical local copy need not be disturbed.
func RecreateTag(ctx context.Context, dir, origin string, t TagSnapshot) error {
	ref := "refs/tags/" + t.Name
	var restore func(context.Context) error
	if t.Remote {
		if err := checkOrigin(ctx, dir, origin); err != nil {
			return err
		}
		push := func(ctx context.Context, expected, value string) error {
			_, err := run(ctx, dir, "push", "--no-follow-tags", "--force-with-lease="+ref+":"+expected, "origin", value+":"+ref)
			return err
		}
		if err := push(ctx, t.Object, ""); err != nil {
			return fmt.Errorf("deleting tag on origin: %w", err)
		}
		restore = func(ctx context.Context) error { return push(ctx, "", t.Object) }
	} else {
		if _, err := run(ctx, dir, "update-ref", "--no-deref", "-d", ref, t.Object); err != nil {
			return err
		}
		restore = func(ctx context.Context) error {
			_, err := run(ctx, dir, "update-ref", "--no-deref", ref, t.Object, "")
			return err
		}
	}
	// Once deletion succeeds finish the pair even if the original task expires.
	recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()
	if err := restore(recovery); err != nil {
		if retry := restore(recovery); retry != nil {
			return fmt.Errorf("restoring %s: %w", t.Name, retry)
		}
	}
	return nil
}
