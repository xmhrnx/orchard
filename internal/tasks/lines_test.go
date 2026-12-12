package tasks

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestJobLinesAcrossWrites(t *testing.T) {
	for _, test := range []struct {
		name     string
		progress bool
		want     []string
	}{
		{"command", false, []string{"100%", "", "finished"}},
		{"signing", true, []string{"0%", "100%", "finished"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			task := &Task{}
			lines := &jobLines{job: &Job{runner: NewRunner(nil), task: task}, progress: test.progress}
			for _, input := range []string{"0%\r", "10", "0%\r", "\n\nfinished"} {
				if n, err := lines.Write([]byte(input)); n != len(input) || err != nil {
					t.Fatalf("Write = %d, %v", n, err)
				}
			}
			lines.flush()
			var got []string
			for _, l := range task.Snapshot().Lines {
				got = append(got, l.Text)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestTruncatedOutputRetainsFollowingLines(t *testing.T) {
	task := &Task{}
	lines := &jobLines{job: &Job{runner: NewRunner(nil), task: task}}
	input := strings.Repeat("a", maxLineBytes+10) + "\nafter\n"
	if n, err := lines.Write([]byte(input)); n != len(input) || err != nil {
		t.Fatalf("Write = %d, %v", n, err)
	}
	got := task.Snapshot().Lines
	if len(got) != 2 || !strings.HasSuffix(got[0].Text, "[truncated]") || got[1].Text != "after" {
		t.Fatal("truncated output lost its marker or following line")
	}
}

func TestScrollbackKeepsLatestLinesInOrder(t *testing.T) {
	task := &Task{}
	const total = 2*maxLines + 13
	for i := range total {
		task.append(Line{Text: strconv.Itoa(i)})
	}
	s := task.Snapshot()
	if len(s.Lines) != maxLines || s.Dropped != total-maxLines {
		t.Fatalf("got %d lines, %d dropped", len(s.Lines), s.Dropped)
	}
	task.append(Line{Text: "newer than the snapshot"})
	for i, line := range s.Lines {
		if want := strconv.Itoa(i + s.Dropped); line.Text != want {
			t.Fatalf("line %d = %q, want %q", i, line.Text, want)
		}
	}
}
