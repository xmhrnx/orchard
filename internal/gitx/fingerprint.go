package gitx

import (
	"encoding/binary"
	"hash"
	"hash/fnv"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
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
	var reader FingerprintReader
	return reader.Read(dir)
}

// FingerprintReader remembers the directories containing loose refs in one
// worktree. Use it from a single watcher goroutine.
type FingerprintReader struct {
	root    string
	dirs    map[string]time.Time
	loose   uint64
	scanned time.Time
}

// Read checks the hot metadata files every time, without enumerating all
// branches and tags again when their directories haven't changed.
func (r *FingerprintReader) Read(dir string) Fingerprint {
	gitDir, common := gitDirs(dir)
	if gitDir == "" {
		return Fingerprint{}
	}
	refs := fnv.New64a()
	stamp := func(path string) {
		if info, err := os.Stat(path); err == nil {
			hashFile(refs, path, info)
		} else {
			hashText(refs, path)
		}
	}
	for _, f := range refFiles {
		stamp(filepath.Join(gitDir, f))
	}
	for _, f := range sharedFiles {
		stamp(filepath.Join(common, f))
	}
	hashNumber(refs, r.looseRefs(filepath.Join(common, "refs")))
	index := fnv.New64a()
	if info, err := os.Stat(filepath.Join(gitDir, "index")); err == nil {
		hashFile(index, "", info)
	}
	return Fingerprint{Refs: refs.Sum64(), Index: index.Sum64()}
}

// Git installs refs by renaming lock files. A new, moved or deleted ref
// therefore changes the timestamp of its containing directory. Recheck
// individual files periodically as well for in-place edits and filesystems
// with coarse timestamps.
func (r *FingerprintReader) looseRefs(root string) uint64 {
	if r.root == root && time.Since(r.scanned) < time.Minute && r.unchanged() {
		return r.loose
	}
	r.root, r.scanned = root, time.Now()
	r.dirs = make(map[string]time.Time)
	h := fnv.New64a()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			r.dirs[path] = info.ModTime()
		}
		hashFile(h, path, info)
		return nil
	})
	if err != nil {
		// A concurrent update can remove a ref during the scan. Retry
		// on the next tick instead of caching an incomplete traversal.
		r.dirs = nil
	}
	r.loose = h.Sum64()
	return r.loose
}

// These run for every repository every couple of seconds, so they feed the
// hash without formatting anything. Hash writes never fail.

func hashFile(h hash.Hash64, path string, info fs.FileInfo) {
	hashText(h, path)
	hashNumber(h, uint64(info.ModTime().UnixNano()))
	hashNumber(h, uint64(info.Size()))
}

func hashText(h hash.Hash64, s string) {
	hashNumber(h, uint64(len(s)))
	_, _ = io.WriteString(h, s)
}

func hashNumber(h hash.Hash64, n uint64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], n)
	_, _ = h.Write(b[:])
}

func (r *FingerprintReader) unchanged() bool {
	for path, stamp := range r.dirs {
		info, err := os.Stat(path)
		if err != nil || !info.ModTime().Equal(stamp) {
			return false
		}
	}
	return len(r.dirs) > 0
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
