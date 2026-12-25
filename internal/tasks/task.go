// Package tasks runs project commands (run, build, dev servers) as
// child processes, keeps their output, and stops them on request.
package tasks

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"orchard/internal/project"
)

// State is where a task is in its life.
type State int

// Task states.
const (
	Running State = iota
	Succeeded
	Failed
	Stopped
)

// A line count alone would let each retained build hold 40 MiB of logs.
const (
	maxLines    = 5000
	maxLogBytes = 512 << 10
)

// Line is one line of a task's output.
type Line struct {
	Text   string
	Stderr bool
	// Info marks lines Orchard writes itself, such as each command.
	Info bool
}

// Task is one run of a sequence of commands in a repository.
type Task struct {
	ID     int
	RepoID string
	Title  string
	// Kind groups tasks by what they do ("run", "build", ...), so a
	// second start of the same kind can replace the first.
	Kind    string
	Dir     string
	Steps   []project.Command
	Started time.Time
	done    chan struct{}

	mu             sync.Mutex
	state          State
	ended          time.Time
	err            error
	lines          []Line
	kept, logBytes int
	dropped        int
	version        uint64
	stop           func()
	stopped        bool
}

// Snapshot is a consistent copy of a task's changing state.
type Snapshot struct {
	State   State
	Ended   time.Time
	Err     error
	Lines   []Line
	Dropped int
}

// Snapshot copies the task's state and output for display.
func (t *Task) Snapshot() Snapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	lines := make([]Line, t.kept)
	start := t.dropped % maxLines
	n := copy(lines, t.lines[start:])
	copy(lines[n:], t.lines[:start])
	return Snapshot{State: t.state, Ended: t.ended, Err: t.err, Lines: lines, Dropped: t.dropped}
}

// State is the task's current state.
func (t *Task) State() State {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state
}

// logSize is how many bytes of output the task holds, and whether it is
// still adding to them.
func (t *Task) logSize() (int, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.logBytes, t.state == Running
}

// Version changes whenever the task's output or state does.
func (t *Task) Version() uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.version
}

// Stop ends the task and every process it started.
func (t *Task) Stop() {
	t.mu.Lock()
	stop := t.stop
	t.stopped = true
	t.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (t *Task) append(l Line) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.appendLocked(l)
}

// Advance both ends of the ring independently so a long line can evict
// several old ones. Clear expired references even when no slot is reused.
func (t *Task) appendLocked(l Line) {
	// Direct job messages bypass the stream writer's line limit.
	if len(l.Text) > maxLogBytes {
		l.Text = strings.ToValidUTF8(l.Text[:maxLineBytes], "") + " … [truncated]"
	}
	for t.kept > 0 && (t.kept == maxLines || t.logBytes+len(l.Text) > maxLogBytes) {
		i := t.dropped % maxLines
		t.logBytes -= len(t.lines[i].Text)
		t.lines[i] = Line{}
		t.dropped++
		t.kept--
	}
	i := (t.dropped + t.kept) % maxLines
	if i == len(t.lines) {
		t.lines = append(t.lines, l)
	} else {
		t.lines[i] = l
	}
	t.kept++
	t.version++
	t.logBytes += len(l.Text)
}

func (t *Task) finish(err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.ended, t.err, t.stop = time.Now(), err, nil
	d := t.ended.Sub(t.Started).Round(100 * time.Millisecond)
	var text string
	switch {
	case t.stopped:
		t.state = Stopped
		text = fmt.Sprintf("Stopped after %s", d)
	case err != nil:
		t.state = Failed
		text = fmt.Sprintf("Failed after %s: %v", d, err)
	default:
		t.state = Succeeded
		text = fmt.Sprintf("Finished in %s", d)
	}
	t.appendLocked(Line{Text: text, Info: true})
}

// Title is the state as shown to people.
func (s State) Title() string {
	return [...]string{"Running", "Succeeded", "Failed", "Stopped"}[s]
}
