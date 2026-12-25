package tasks

import (
	"strings"
	"testing"
)

// finished is a done task holding size bytes of output.
func finished(repoID string, size int) *Task {
	t := &Task{RepoID: repoID, state: Succeeded, done: make(chan struct{})}
	close(t.done)
	for size > 0 {
		n := min(size, maxLineBytes)
		t.append(Line{Text: strings.Repeat("x", n)})
		size -= n
	}
	return t
}

func TestFinishedOutputStaysWithinBudget(t *testing.T) {
	r := NewRunner(nil)
	for range 20 {
		r.tasks = append(r.tasks, finished("other", maxLogBytes))
	}
	running := finished("other", maxLogBytes)
	running.state = Running
	r.tasks = append([]*Task{running}, r.tasks...)
	newest := r.tasks[len(r.tasks)-1]
	r.trim()

	if want := 1 + maxFinishedBytes/maxLogBytes; len(r.tasks) != want {
		t.Fatalf("kept %d tasks, want %d", len(r.tasks), want)
	}
	if r.tasks[0] != running || r.tasks[len(r.tasks)-1] != newest {
		t.Fatal("dropped a running task or the newest one")
	}
}

func TestForgetDropsOnlyFinishedTasksOfThatRepository(t *testing.T) {
	r := NewRunner(nil)
	running := finished("gone", 1)
	running.state = Running
	kept := finished("kept", 1)
	r.tasks = []*Task{finished("gone", 1), running, kept}
	r.Forget("gone")
	if len(r.tasks) != 2 || r.tasks[0] != running || r.tasks[1] != kept {
		t.Fatalf("left %d tasks", len(r.tasks))
	}
}

func TestVersionMovesWithOutputAndState(t *testing.T) {
	task := &Task{}
	before := task.Version()
	task.append(Line{Text: "hello"})
	printed := task.Version()
	task.finish(nil)
	if printed == before || task.Version() == printed {
		t.Fatal("a change went unnoticed")
	}
}
