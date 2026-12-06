package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFingerprintMovesWithRefsAndIndex(t *testing.T) {
	dir := newRepo(t)
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-c", "user.name=T", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	start := ReadFingerprint(dir)
	if start.Refs == 0 || start.Index == 0 {
		t.Fatalf("empty fingerprint for a repository: %+v", start)
	}
	if again := ReadFingerprint(dir); again != start {
		t.Fatalf("fingerprint moved without a change: %+v then %+v", start, again)
	}

	git("tag", "v9")
	tagged := ReadFingerprint(dir)
	if tagged.Refs == start.Refs {
		t.Error("a new tag didn't move the refs fingerprint")
	}

	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "new.txt")
	staged := ReadFingerprint(dir)
	if staged.Index == tagged.Index {
		t.Error("staging a file didn't move the index fingerprint")
	}

	git("remote", "add", "upstream", "https://example.com/x.git")
	if ReadFingerprint(dir).Refs == staged.Refs {
		t.Error("adding a remote didn't move the refs fingerprint")
	}
}

func TestFingerprintOfAFolderThatIsNoRepository(t *testing.T) {
	if got := ReadFingerprint(t.TempDir()); got != (Fingerprint{}) {
		t.Errorf("got %+v, want zeros", got)
	}
}
