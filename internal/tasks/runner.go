package tasks

import (
	"context"
	"slices"
	"sync"
	"time"

	"orchard/internal/project"
)

// Runner starts tasks and remembers them per repository. Its methods are
// safe from any goroutine; changed is called (at most every 50ms) when
// a task's output or state changes, so a UI can redraw.
type Runner struct {
	mu      sync.Mutex
	nextID  int
	tasks   []*Task
	changed func()
	pending bool
}

const (
	// keepFinished is how many finished tasks a repository keeps.
	keepFinished = 6
	// maxFinishedBytes is how much output finished tasks keep between
	// them, over all repositories. The oldest go first.
	maxFinishedBytes = 2 << 20
)

// NewRunner returns a runner reporting changes to changed.
func NewRunner(changed func()) *Runner { return &Runner{changed: changed} }

// Start runs steps one after another in dir, stopping at the first
// failure. A running task of the same repository and kind is stopped
// first, so pressing Run again restarts the app.
func (r *Runner) Start(repoID, dir, kind, title string, steps []project.Command) *Task {
	// The command plan outlives the caller and is also used for restarts.
	steps = slices.Clone(steps)
	for i := range steps {
		steps[i].Args = slices.Clone(steps[i].Args)
	}
	return r.start(repoID, dir, kind, title, steps, func(ctx context.Context, j *Job) error {
		for _, step := range j.task.Steps {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := j.runStep(step); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Runner) start(repoID, dir, kind, title string, steps []project.Command, work func(context.Context, *Job) error) *Task {
	r.mu.Lock()
	for _, t := range r.tasks {
		if t.RepoID == repoID && t.Kind == kind && t.State() == Running {
			t.Stop()
		}
	}
	r.nextID++
	ctx, cancel := context.WithCancel(context.Background())
	t := &Task{
		ID: r.nextID, RepoID: repoID, Title: title, Kind: kind, Dir: dir,
		Steps: steps, Started: time.Now(), stop: cancel, done: make(chan struct{}),
	}
	r.tasks = append(r.tasks, t)
	r.prune(repoID)
	r.trim()
	r.mu.Unlock()
	go func() {
		defer close(t.done)
		defer cancel()
		t.finish(work(ctx, &Job{ctx: ctx, task: t, runner: r}))
		r.notify()
	}()
	r.notify()
	return t
}

// Tasks returns a repository's tasks, oldest first.
func (r *Runner) Tasks(repoID string) []*Task {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*Task
	for _, t := range r.tasks {
		if t.RepoID == repoID {
			out = append(out, t)
		}
	}
	return out
}

// AnyRunning includes jobs in repositories other than the one on screen.
func (r *Runner) AnyRunning() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range r.tasks {
		if t.State() == Running {
			return true
		}
	}
	return false
}

// Running reports whether a repository has a running task of a kind.
func (r *Runner) Running(repoID, kind string) *Task {
	for _, t := range r.Tasks(repoID) {
		if t.Kind == kind && t.State() == Running {
			return t
		}
	}
	return nil
}

// Remove forgets a finished task.
// It must release the lock before notifying, which takes it again.
func (r *Runner) Remove(t *Task) {
	r.mu.Lock()
	r.tasks = slices.DeleteFunc(r.tasks, func(x *Task) bool { return x == t && t.State() != Running })
	r.mu.Unlock()
	r.notify()
}

// Forget drops the finished tasks of repositories no longer tracked.
// Running ones carry on until they end or Orchard quits.
func (r *Runner) Forget(repoIDs ...string) {
	r.mu.Lock()
	r.tasks = slices.DeleteFunc(r.tasks, func(t *Task) bool {
		return slices.Contains(repoIDs, t.RepoID) && t.State() != Running
	})
	r.mu.Unlock()
	r.notify()
}

// StopAll stops every running task, when the app quits.
func (r *Runner) StopAll() {
	r.mu.Lock()
	tasks := append([]*Task(nil), r.tasks...)
	r.mu.Unlock()
	for _, t := range tasks {
		if t.State() == Running {
			t.Stop()
		}
	}
	// Wait for child processes to exit and signing jobs to remove their
	// private staging files. All tasks share a single shutdown deadline.
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	for _, t := range tasks {
		select {
		case <-t.done:
		case <-timeout.C:
			return
		}
	}
}

// prune drops a repository's oldest finished tasks beyond keepFinished.
func (r *Runner) prune(repoID string) {
	finished := 0
	for i, t := range slices.Backward(r.tasks) {

		if t.RepoID != repoID || t.State() == Running {
			continue
		}
		if finished++; finished > keepFinished {
			r.tasks = slices.Delete(r.tasks, i, i+1)
		}
	}
}

// trim drops the oldest finished tasks once finished output is over
// budget. The newest finished task always stays.
func (r *Runner) trim() {
	total := 0
	for i, t := range slices.Backward(r.tasks) {
		size, running := t.logSize()
		if running {
			continue
		}
		if total > 0 && total+size > maxFinishedBytes {
			r.tasks = slices.Delete(r.tasks, i, i+1)
			continue
		}
		total += size
	}
}

// notify tells the UI about changes, at most every 50ms.
func (r *Runner) notify() {
	r.mu.Lock()
	if r.pending || r.changed == nil {
		r.mu.Unlock()
		return
	}
	r.pending = true
	r.mu.Unlock()
	time.AfterFunc(50*time.Millisecond, func() {
		r.mu.Lock()
		r.pending = false
		r.mu.Unlock()
		r.changed()
	})
}
