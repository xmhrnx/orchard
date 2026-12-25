//go:build integration

package gitx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileActionsUseLiteralNames(t *testing.T) {
	t.Parallel()
	dir := newRepo(t)
	ctx := t.Context()
	const selected, other = "page[1].txt", "page1.txt"
	write := func(text string) {
		t.Helper()
		for _, name := range []string{selected, other} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text+name+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	checkStaged := func(name string) {
		t.Helper()
		st, err := ReadStatus(ctx, dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(st.Staged) != 1 || st.Staged[0].Path != name {
			t.Errorf("staged %v, want only %s", st.Staged, name)
		}
	}
	write("before ")
	if err := Stage(ctx, dir, selected); err != nil {
		t.Fatal(err)
	}
	checkStaged(selected)
	if err := Stage(ctx, dir, other); err != nil {
		t.Fatal(err)
	}
	if err := Unstage(ctx, dir, selected); err != nil {
		t.Fatal(err)
	}
	checkStaged(other)
	if err := Stage(ctx, dir); err != nil {
		t.Fatal(err)
	}
	write("after ")
	for _, staged := range []bool{true, false} {
		lines, err := FileDiff(ctx, dir, FileChange{Path: selected}, staged)
		if err != nil || len(lines) == 0 {
			t.Fatalf("diff (staged %t) = %v, %v", staged, lines, err)
		}
		for _, line := range lines {
			if strings.Contains(line.Text, other) {
				t.Errorf("diff for %s includes %s", selected, other)
				break
			}
		}
	}
	if err := Discard(ctx, dir, []string{selected}, nil); err != nil {
		t.Fatal(err)
	}
	st, err := ReadSummary(ctx, dir)
	if err != nil || st.ChangeCount() != 2 {
		t.Fatalf("summary = %+v, %v", st, err)
	}
	for name, prefix := range map[string]string{selected: "before ", other: "after "} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(data) != prefix+name+"\n" {
			t.Errorf("after discard, %s contains %q, %v", name, data, err)
		}
	}
}

func TestUnstageBeforeFirstCommit(t *testing.T) {
	t.Parallel()
	if !Available() {
		t.Skip("git not installed")
	}
	ctx, dir := t.Context(), t.TempDir()
	if err := Init(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "first.txt"), []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Stage(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if err := Unstage(ctx, dir); err != nil {
		t.Fatal(err)
	}
	st, err := ReadStatus(ctx, dir)
	if err != nil || len(st.Staged) != 0 || len(st.Untracked) != 1 || st.Untracked[0].Path != "first.txt" {
		t.Fatalf("status = %+v, %v", st, err)
	}
}

func TestDiscardRechecksUntrackedPaths(t *testing.T) {
	t.Parallel()
	ctx, dir := t.Context(), newRepo(t)
	const keep, remove = "staged.txt", "remove.txt"
	for _, name := range []string{keep, remove} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := Stage(ctx, dir, keep); err != nil {
		t.Fatal(err)
	}
	if err := Discard(ctx, dir, nil, []string{keep, remove}); err != nil {
		t.Fatal(err)
	}
	st, err := ReadStatus(ctx, dir)
	if err != nil || len(st.Untracked) != 0 || len(st.Unstaged) != 0 || len(st.Staged) != 1 || st.Staged[0].Path != keep {
		t.Fatalf("status = %+v, %v", st, err)
	}
	if _, err := FileDiff(ctx, dir, FileChange{Path: remove, Kind: Untracked}, false); err == nil {
		t.Error("missing file produced a successful diff")
	}
}
