package changes

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"orchard/internal/core"
	"orchard/internal/gitx"
	"orchard/internal/store"
	"orchard/ui/env"
)

// Hold completed queries until the UI has moved on, then deliver them out
// of order. Both repositories deliberately use the same file name.
func TestLatestDiffOwnsPane(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git unavailable")
	}
	st := store.OpenAt(filepath.Join(t.TempDir(), "state.json"))
	var repos []store.Repo
	for _, id := range []string{"first", "second"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte(id+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		repos = append(repos, store.Repo{ID: id, Path: dir})
	}
	if err := st.Save(store.State{Repos: repos}); err != nil {
		t.Fatal(err)
	}
	pending := make(chan func(), 2)
	ws, err := core.New(func(fn func()) { pending <- fn }, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	v := New(&env.Env{WS: ws})
	request := func(id string) func() {
		t.Helper()
		v.repoID = id
		v.show(gitx.FileChange{Path: "notes.txt", Kind: gitx.Untracked}, false)
		select {
		case fn := <-pending:
			return fn
		case <-time.After(5 * time.Second):
			t.Fatal("diff did not finish")
			return nil
		}
	}
	first := request("first")
	second := request("second")
	second()
	first()
	for _, line := range v.lines {
		if line.Kind == gitx.LineAdded && strings.Contains(line.Text, "second") {
			return
		}
	}
	t.Fatalf("expected second repository's diff, got %v", v.lines)
}
