package gitx

import (
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Fingerprint summarises a repository's git metadata by the size and
// modification time of the files git rewrites when something happens,
// so a change made anywhere (a terminal, an editor, another app) can be
// noticed without running git. Equal fingerprints mean nothing moved.
type Fingerprint struct {
	// Refs covers HEAD, branches, tags, stashes, remotes and the state
	// of a merge or rebase: what history, branch and tag views show.
	Refs uint64
	// Index covers the staging area, which add, reset and commit write.
	Index uint64
}

// refFiles are the files in the repository's own git directory that
// move with HEAD or an operation in progress.
var refFiles = []string{"HEAD", "ORIG_HEAD", "FETCH_HEAD", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "logs/HEAD", "rebase-merge", "rebase-apply"}

// sharedFiles live in the common directory that linked worktrees share.
var sharedFiles = []string{"packed-refs", "config", "logs/refs/stash"}

// ReadFingerprint reads the fingerprint of the repository at dir. It
// only stats files; a folder that isn't a repository gives zeros.
func ReadFingerprint(dir string) Fingerprint {
	gitDir, common := gitDirs(dir)
	if gitDir == "" {
		return Fingerprint{}
	}
	refs := fnv.New64a()
	stamp := func(path string) {
		if info, err := os.Stat(path); err == nil {
			fmt.Fprintf(refs, "%s:%d:%d;", path, info.ModTime().UnixNano(), info.Size())
		} else {
			fmt.Fprintf(refs, "%s:-;", path)
		}
	}
	for _, f := range refFiles {
		stamp(filepath.Join(gitDir, f))
	}
	for _, f := range sharedFiles {
		stamp(filepath.Join(common, f))
	}
	// git replaces a ref by renaming a lock file over it, which also
	// moves its folder's time; stamping every entry catches each ref.
	_ = filepath.WalkDir(filepath.Join(common, "refs"), func(path string, d fs.DirEntry, err error) error {
		if err == nil {
			stamp(path)
		}
		return nil
	})
	index := fnv.New64a()
	if info, err := os.Stat(filepath.Join(gitDir, "index")); err == nil {
		fmt.Fprintf(index, "%d:%d", info.ModTime().UnixNano(), info.Size())
	}
	return Fingerprint{Refs: refs.Sum64(), Index: index.Sum64()}
}

// gitDirs finds a work tree's git directory and the common directory
// it shares with other worktrees (the same folder for most clones).
func gitDirs(dir string) (gitDir, common string) {
	dotGit := filepath.Join(dir, ".git")
	info, err := os.Stat(dotGit)
	switch {
	case err != nil:
		return "", ""
	case info.IsDir():
		gitDir = dotGit
	default:
		// A linked worktree or submodule: ".git" names the real folder.
		data, err := os.ReadFile(dotGit)
		if err != nil {
			return "", ""
		}
		target, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir:")
		if !ok {
			return "", ""
		}
		gitDir = resolve(dir, strings.TrimSpace(target))
	}
	common = gitDir
	if data, err := os.ReadFile(filepath.Join(gitDir, "commondir")); err == nil {
		common = resolve(gitDir, strings.TrimSpace(string(data)))
	}
	return gitDir, common
}

func resolve(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}
