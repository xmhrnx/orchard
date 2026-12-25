package tasks

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"orchard/internal/project"
	"orchard/internal/tools"
)

// Job runs cancellable preparation and cleanup around child commands. Commands
// and their environment are not retained in task history.
type Job struct {
	ctx    context.Context
	task   *Task
	runner *Runner
}

// StartJob runs work as a task, for steps that a command line can't express.
func (r *Runner) StartJob(repoID, dir, kind, title string, work func(context.Context, *Job) error) *Task {
	return r.start(repoID, dir, kind, title, nil, work)
}

// Log adds a line written by Orchard itself.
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
	cmd := j.command(bin, args)
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	if show {
		w := &jobLines{job: j, progress: true}
		e := &jobLines{job: j, stderr: true, progress: true}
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

// command gives every step the task cancellation signal. Let os/exec own
// the pipes so WaitDelay also bounds the wait for inherited descriptors.
func (j *Job) command(bin string, args []string) *exec.Cmd {
	cmd := exec.CommandContext(j.ctx, bin, args...)
	cmd.Dir = j.task.Dir
	cmd.Env = append(os.Environ(), "PATH="+tools.SearchPath(), "FORCE_COLOR=0", "NO_COLOR=1")
	isolate(cmd)
	cmd.Cancel = func() error { killTree(cmd); return nil }
	cmd.WaitDelay = 3 * time.Second
	return cmd
}

// runStep runs ordinary project commands whose arguments can be logged.
func (j *Job) runStep(step project.Command) error {
	if len(step.Args) == 0 {
		return errors.New("project command is empty")
	}
	display := "$ " + strings.Join(step.Args, " ")
	bin, err := tools.Find(step.Args[0])
	if err != nil {
		j.Log(display)
		if hint := project.InstallHint(step.Args[0]); hint != "" {
			j.Log(hint)
		}
		j.Log("Looked in: " + strings.ReplaceAll(tools.SearchPath(), string(os.PathListSeparator), "  "))
		return err
	}
	j.Log(display + "    (" + bin + ")")
	cmd := j.command(bin, step.Args[1:])
	if step.Askpass {
		cmd.Env = append(cmd.Env, tools.AskpassEnv()...)
	}
	out := &jobLines{job: j}
	errOut := &jobLines{job: j, stderr: true}
	cmd.Stdout, cmd.Stderr = out, errOut
	defer out.flush()
	defer errOut.flush()
	return cmd.Run()
}
