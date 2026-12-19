package gitx

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ReleaseCommit compares the checkout with the live origin branch. A cached
// remote-tracking ref can still be at the failed build, even after a fix was
// pushed from another machine. Never move the checkout or merge for the user.
func ReleaseCommit(ctx context.Context, dir string, tag TagSnapshot) (commit, source string, err error) {
	head, err := HeadCommit(ctx, dir)
	if err != nil {
		return "", "", err
	}
	remote, ref, err := originBranchTip(ctx, dir, head == tag.Commit)
	if err != nil {
		return "", "", err
	}
	commit, source = head, "local HEAD"
	if remote != "" && remote != head {
		if err := ensureCommit(ctx, dir, ref, remote); err != nil {
			return "", "", err
		}
		base, err := run(ctx, dir, "merge-base", head, remote)
		if err != nil {
			return "", "", fmt.Errorf("comparing local and origin commits: %w", err)
		}
		switch strings.TrimSpace(base) {
		case head:
			commit, source = remote, "origin/"+strings.TrimPrefix(ref, "refs/heads/")
		case remote:
			// The checkout includes an unpublished fix.
		default:
			return "", "", errors.New("local and origin histories have diverged. Reconcile them before recreating the release")
		}
	}
	if commit != tag.Commit {
		if !tag.Local {
			if err := ensureCommit(ctx, dir, "refs/tags/"+tag.Name, tag.Commit); err != nil {
				return "", "", err
			}
		}
		if _, err := run(ctx, dir, "merge-base", "--is-ancestor", tag.Commit, commit); err != nil {
			return "", "", fmt.Errorf("%s does not advance %s. Select the branch containing the fix", source, tag.Name)
		}
	}
	return commit, source, nil
}

// Prefer the branch tracked on origin, including differently named upstreams.
// A detached checkout at a release tag has no branch, so consult origin's HEAD.
func originBranchTip(ctx context.Context, dir string, atTag bool) (string, string, error) {
	branch, err := run(ctx, dir, "branch", "--show-current")
	if err != nil {
		return "", "", err
	}
	branch = strings.TrimSpace(branch)
	ref := "refs/heads/" + branch
	if branch != "" {
		upstream, err := run(ctx, dir, "for-each-ref", "--format=%(refname) %(upstream:remotename) %(upstream:remoteref)", ref)
		if err != nil {
			return "", "", err
		}
		for line := range strings.Lines(upstream) {
			f := strings.Fields(line)
			if len(f) == 3 && f[0] == ref && f[1] == "origin" {
				ref = f[2]
			}
		}
	}
	out, err := run(ctx, dir, "ls-remote", "--symref", "origin", "HEAD", ref)
	if err != nil {
		return "", "", err
	}
	var remote, defaultTip string
	defaultRef := "HEAD"
	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		switch {
		case len(f) == 3 && f[0] == "ref:" && f[2] == "HEAD":
			defaultRef = f[1]
		case len(f) == 2 && f[1] == "HEAD":
			defaultTip = f[0]
		case len(f) == 2 && f[1] == ref:
			remote = f[0]
		}
	}
	if branch == "" || (remote == "" && atTag) {
		remote, ref = defaultTip, defaultRef
	}
	return remote, ref, nil
}

// Fetch only missing objects. Leave local branches, tags and FETCH_HEAD alone.
func ensureCommit(ctx context.Context, dir, ref, oid string) error {
	if _, err := run(ctx, dir, "cat-file", "-e", oid+"^{commit}"); err == nil {
		return nil
	}
	if _, err := run(ctx, dir, "fetch", "--no-tags", "--no-write-fetch-head", "--refmap=", "origin", ref); err != nil {
		return err
	}
	_, err := run(ctx, dir, "cat-file", "-e", oid+"^{commit}")
	return err
}
