package tasks

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"orchard/internal/project"
)

func TestLongLineDrainsBothPipes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	r := NewRunner(nil)
	defer r.StopAll()
	task := r.Start("repo", t.TempDir(), "build", "Build", []project.Command{
		sh("head -c 2097152 /dev/zero; echo; echo after; head -c 2097152 /dev/zero >&2; echo >&2; echo error >&2"),
	})
	select {
	case <-task.done:
	case <-time.After(5 * time.Second):
		t.Fatal("command blocked writing an oversized line")
	}
	if task.State() != Succeeded {
		t.Fatalf("task with oversized lines did not finish successfully, state = %v", task.State())
	}
	var out, stderr bool
	for _, l := range task.Snapshot().Lines {
		if !l.Info {
			out = out || !l.Stderr && l.Text == "after"
			stderr = stderr || l.Stderr && l.Text == "error"
		}
	}
	if !out || !stderr {
		t.Fatalf("lost output after oversized lines, stdout = %t, stderr = %t", out, stderr)
	}
}

func TestStopAllWaitsForCommands(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	r := NewRunner(nil)
	task := r.Start("repo", t.TempDir(), "run", "Run", []project.Command{sh("sleep 30")})
	r.StopAll()
	if task.State() != Stopped {
		t.Fatalf("StopAll returned while task was %v", task.State())
	}
	s := task.Snapshot()
	if len(s.Lines) == 0 || !strings.HasPrefix(s.Lines[len(s.Lines)-1].Text, "Stopped after") {
		t.Fatal("StopAll returned before the last line")
	}
}

func TestStartOwnsCommandPlan(t *testing.T) {
	r := NewRunner(nil)
	steps := []project.Command{{Args: []string{"no-such-tool-orchard"}}}
	task := r.Start("repo", t.TempDir(), "run", "Run", steps)
	steps[0].Args[0] = "other"
	steps[0] = project.Command{}
	if s := waitFor(t, task); s.State != Failed {
		t.Fatalf("state = %v", s.State)
	}
	if len(task.Steps[0].Args) != 1 || task.Steps[0].Args[0] != "no-such-tool-orchard" {
		t.Fatal("caller mutation changed task history")
	}
}
