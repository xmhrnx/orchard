package tasks

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"orchard/internal/tools"
)

// Job runs cancellable preparation and cleanup around child commands. Commands
// and their environment are not retained in task history.
type Job struct {
	ctx    context.Context
	task   *Task
	runner *Runner
}

func (r *Runner) StartJob(repoID, dir, kind, title string, work func(context.Context, *Job) error) *Task {
	return r.start(repoID, dir, kind, title, nil, func(t *Task) error {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		t.mu.Lock()
		t.stop = cancel
		if t.stopped {
			cancel()
		}
		t.mu.Unlock()
		return work(ctx, &Job{ctx: ctx, task: t, runner: r})
	})
}

func (j *Job) Log(text string) {
	j.task.append(Line{Text: text, Info: true})
	j.runner.notify()
}

// Run shows output only for ordinary build commands. Sensitive commands send
// output to the given writer (or discard it), with a fixed description instead
// of echoing their arguments. Empty env values override inherited settings.
func (j *Job) Run(label, bin string, args []string, env map[string]string, show bool, output io.Writer) error {
	if err := j.ctx.Err(); err != nil {
		return err
	}
	if label != "" {
		j.Log(label)
	}
	if !strings.ContainsAny(bin, "/\\") {
		name := bin
		var err error
		bin, err = tools.Find(name)
		if err != nil {
			return fmt.Errorf("%s was not found; check your developer tools", name)
		}
	}
	cmd := exec.CommandContext(j.ctx, bin, args...)
	cmd.Dir = j.task.Dir
	cmd.Env = append(os.Environ(), "PATH="+tools.SearchPath(), "FORCE_COLOR=0", "NO_COLOR=1")
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	isolate(cmd)
	cmd.Cancel = func() error { killTree(cmd); return nil }
	cmd.WaitDelay = 3 * time.Second
	if show {
		w := &jobLines{job: j}
		e := &jobLines{job: j, stderr: true}
		cmd.Stdout, cmd.Stderr = w, e
		if output != nil {
			cmd.Stdout = io.MultiWriter(w, output)
		}
		defer w.flush()
		defer e.flush()
	} else {
		if output == nil {
			output = io.Discard
		}
		cmd.Stdout, cmd.Stderr = output, io.Discard
	}
	if err := cmd.Run(); err != nil {
		if j.ctx.Err() != nil {
			return j.ctx.Err()
		}
		// Never pass through an exec error that may quote a secret argument
		// or malformed environment entry.
		return fmt.Errorf("%s failed", label)
	}
	return nil
}

type jobLines struct {
	job    *Job
	stderr bool
	mu     sync.Mutex
	line   []byte
}

func (w *jobLines) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := len(p)
	for len(p) != 0 {
		i := bytes.IndexAny(p, "\r\n")
		if i < 0 {
			i = len(p)
		}
		room := min(i, 8192-len(w.line))
		w.line = append(w.line, p[:room]...)
		p = p[i:]
		if len(p) > 0 {
			w.flush()
			p = p[1:]
		}
	}
	return n, nil
}

func (w *jobLines) flush() {
	if len(w.line) > 0 {
		w.job.task.append(Line{Text: stripANSI(string(w.line)), Stderr: w.stderr})
		w.job.runner.notify()
		w.line = w.line[:0]
	}
}
