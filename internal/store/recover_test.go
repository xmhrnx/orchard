package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveKeepsAStateFileThatDidNotLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	const broken = `{"repos":[{"id":"1","path":"/src/a"}`
	if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	s := OpenAt(path)
	st, err := s.Load()
	if err == nil {
		t.Fatal("a cut-off file loaded without an error")
	}
	for range 2 { // Only the first save may touch the backup.
		if err := s.Save(st); err != nil {
			t.Fatal(err)
		}
	}
	kept, err := os.ReadFile(path + BackupSuffix)
	if err != nil || string(kept) != broken {
		t.Fatalf("backup = %q, %v", kept, err)
	}
	if _, err := s.Load(); err != nil {
		t.Fatalf("the new file does not load: %v", err)
	}
}
