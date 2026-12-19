package gitx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// HeadCommit resolves the checked-out commit, including unpublished fixes.
func HeadCommit(ctx context.Context, dir string) (string, error) {
	hash, err := run(ctx, dir, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", fmt.Errorf("reading the latest commit: %w", err)
	}
	return strings.TrimSpace(hash), nil
}

// ReplacementObject prepares the object before deleting a release or tag.
// A lightweight tag points directly to the commit. An annotation must be
// rebuilt because its object header and any signature cover the old commit.
func ReplacementObject(ctx context.Context, dir, backup string, t TagSnapshot, target string) (string, error) {
	if target == t.Commit {
		return "", errors.New("the replacement tag must point to a newer commit")
	}
	if t.Object == t.Commit {
		return target, nil
	}

	message, signed, err := TagAnnotation(ctx, dir, backup)
	if err != nil {
		return "", err
	}
	flag := "-a"
	if signed {
		flag = "-s"
	}
	return buildAnnotatedTag(ctx, dir, t.Name, target, flag, message)
}

// TagAnnotation reads the original message without the tag's signature.
func TagAnnotation(ctx context.Context, dir, backup string) (string, bool, error) {
	contents, err := run(ctx, dir, "for-each-ref", "--format=%(contents:signature)%00%(contents)", backup)
	if err != nil {
		return "", false, err
	}
	signature, message, ok := strings.Cut(strings.TrimSuffix(contents, "\n"), "\x00")
	if !ok || !strings.HasSuffix(message, signature) {
		return "", false, errors.New("cannot read the original tag annotation")
	}
	return strings.TrimSuffix(message, signature), signature != "", nil
}

// Git signs the tag name as well as the commit. Use a private refs directory
// so git tag can use the real name without overwriting a user's local tag.
// Only the new object is written into the repository's object database.
func buildAnnotatedTag(ctx context.Context, dir, name, target, flag, message string) (string, error) {
	common, err := run(ctx, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	common = strings.TrimSuffix(common, "\n")
	tmp, err := os.MkdirTemp("", "orchard-tag-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	format := "sha1"
	if len(target) == 64 {
		format = "sha256"
	}
	if _, err = run(ctx, dir, "init", "--bare", "--template=", "--object-format="+format, tmp); err != nil {
		return "", err
	}
	cmd := command(ctx, dir, "--git-dir="+tmp, "-c", "include.path="+filepath.Join(common, "config"),
		"-c", "core.hooksPath="+filepath.Join(tmp, "hooks"), "tag", flag, "--cleanup=verbatim", "-F", "-", "--", name, target)
	cmd.Env = append(cmd.Env, "GIT_OBJECT_DIRECTORY="+filepath.Join(common, "objects"))
	cmd.Stdin = strings.NewReader(message)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", &Error{Args: []string{"tag"}, Stderr: stderr.String(), Err: err}
	}
	oid, err := run(ctx, tmp, "rev-parse", "--verify", "refs/tags/"+name)
	return strings.TrimSpace(oid), err
}
