package gitx

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Stage adds paths to the index; no paths stages everything.
func Stage(ctx context.Context, dir string, paths ...string) error {
	args := []string{"--literal-pathspecs", "add", "--all", "--"}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	_, err := run(ctx, dir, append(args, paths...)...)
	return err
}

// Unstage removes paths from the index, keeping the work-tree changes.
func Unstage(ctx context.Context, dir string, paths ...string) error {
	// A path-limited reset also works before the first commit, where
	// restore --staged would fail to resolve HEAD.
	args := []string{"--literal-pathspecs", "reset", "--"}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	_, err := run(ctx, dir, append(args, paths...)...)
	return err
}

// Discard throws away work-tree changes to tracked paths and deletes the
// untracked ones. Git must treat names from status literally, even when
// they contain pathspec characters such as brackets.
func Discard(ctx context.Context, dir string, tracked, untracked []string) error {
	// Status lists individual files. Refuse to recursively clean a directory
	// that appeared in place of a file while the confirmation was open.
	for _, p := range untracked {
		if !filepath.IsLocal(p) {
			return fmt.Errorf("invalid untracked path %q", p)
		}
		info, err := os.Lstat(filepath.Join(dir, p))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if info.IsDir() {
			return fmt.Errorf("refusing to discard a directory: %s", p)
		}
	}
	if len(tracked) > 0 {
		args := []string{"--literal-pathspecs", "restore", "--worktree", "--"}
		if _, err := run(ctx, dir, append(args, tracked...)...); err != nil {
			return err
		}
	}
	if len(untracked) > 0 {
		// Git checks the current index and ignore rules before removing files.
		args := []string{"--literal-pathspecs", "clean", "-q", "-f", "--"}
		_, err := run(ctx, dir, append(args, untracked...)...)
		return err
	}
	return nil
}
