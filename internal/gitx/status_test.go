package gitx

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseStatus(t *testing.T) {
	out := "# branch.oid abc123\x00# branch.head main\x00# branch.upstream origin/main\x00# branch.ab +2 -3\x00# stash 1\x00" +
		"1 M. N... 100644 100644 100644 aaa bbb staged.go\x00" +
		"1 .M N... 100644 100644 100644 aaa bbb edited.go\x00" +
		"2 R. N... 100644 100644 100644 aaa bbb R100 new.go\x00old.go\x00" +
		"? draft.txt\x00"
	st, err := scanStatus(strings.NewReader(out), false)
	if err != nil {
		t.Fatal(err)
	}
	if st.Branch != "main" || st.Upstream != "origin/main" || st.Ahead != 2 || st.Behind != 3 || st.Stashes != 1 {
		t.Fatalf("header parsed wrong: %+v", st)
	}
	if len(st.Staged) != 2 || st.Staged[1].Kind != Renamed || st.Staged[1].OrigPath != "old.go" {
		t.Errorf("staged = %+v", st.Staged)
	}
	if len(st.Unstaged) != 1 || st.Unstaged[0].Path != "edited.go" {
		t.Errorf("unstaged = %+v", st.Unstaged)
	}
	if len(st.Untracked) != 1 || st.ChangeCount() != 4 {
		t.Errorf("untracked = %+v, count %d", st.Untracked, st.ChangeCount())
	}
}

func TestStatusSummaryMatchesFileLists(t *testing.T) {
	out := "# branch.oid abc123\x00# branch.head main\x00# branch.upstream origin/main\x00# branch.ab +2 -3\x00# stash 1\x00" +
		"1 MM N... 100644 100644 100644 aaa bbb two changes\x00" +
		"1 D. N... 100644 000000 000000 aaa bbb replaced.go\x00" +
		"2 RM N... 100644 100644 100644 aaa bbb R100 new name\x00? old name\x00" +
		"u UU N... 100644 100644 100644 100644 aaa bbb ccc conflict\nname\x00" +
		"? replaced.go\x00? draft.txt\x00"
	full, err := scanStatus(strings.NewReader(out), false)
	if err != nil {
		t.Fatal(err)
	}
	if full.SummaryOnly() || len(full.Staged) != 3 || len(full.Unstaged) != 2 || len(full.Conflicted) != 1 || full.Conflicted[0].Path != "conflict\nname" || full.Staged[2].OrigPath != "? old name" || len(full.Untracked) != 2 {
		t.Fatalf("file detail = %+v", full)
	}
	summary, err := scanStatus(strings.NewReader(out), true)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(summary, full.Summary()) || !summary.SummaryOnly() || !summary.Dirty() || summary.ChangeCount() != 5 || !summary.HasConflicts() {
		t.Fatalf("summary = %+v, full = %+v", summary, full)
	}
	if summary.Staged != nil || summary.Unstaged != nil || summary.Conflicted != nil || summary.Untracked != nil {
		t.Fatal("summary retained changed paths")
	}
}

func BenchmarkStatusSummary(b *testing.B) {
	out := strings.Repeat("1 MM N... 100644 100644 100644 aaa bbb path/to/file.go\x00", 6000)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := scanStatus(strings.NewReader(out), true); err != nil {
			b.Fatal(err)
		}
	}
}
