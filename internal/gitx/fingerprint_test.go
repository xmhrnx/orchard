package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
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

func TestFingerprintReaderTracksNestedDirectories(t *testing.T) {
	dir := newRepo(t)
	var reader FingerprintReader
	start := reader.Read(dir)
	if got := reader.Read(dir); got != start {
		t.Fatal("unchanged repository moved")
	}
	nested := filepath.Join(dir, ".git", "refs", "tags", "series")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	// Make the directory timestamps distinct even on coarse filesystems.
	setTime := func(path string) {
		t.Helper()
		stamp := time.Now().Add(-time.Hour)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	setTime(filepath.Dir(nested))
	before := reader.Read(dir)
	if before.Refs == start.Refs {
		t.Fatal("new nested directory missed")
	}
	tag := filepath.Join(nested, "v1")
	if err := os.WriteFile(tag, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	setTime(nested)
	after := reader.Read(dir)
	if after.Refs == before.Refs {
		t.Fatal("new tag in nested directory missed")
	}
	if err := os.WriteFile(tag, []byte("updated"), 0o600); err != nil {
		t.Fatal(err)
	}
	reader.scanned = time.Now().Add(-2 * time.Minute)
	if reader.Read(dir).Refs == after.Refs {
		t.Fatal("full scan missed in-place ref update")
	}
}
