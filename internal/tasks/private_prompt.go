package tasks

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"time"

	"github.com/creack/pty"
)

// RunWithPassword answers one secure terminal prompt. The password is not an
// argument or environment variable, and terminal output is never logged.
func (j *Job) RunWithPassword(label, bin string, args []string, password string) error {
	j.Log(label)
	ctx, cancel := context.WithTimeout(j.ctx, 45*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = j.task.Dir
	cmd.Env = append(os.Environ(), "LC_ALL=C", "NO_COLOR=1")
	cmd.Cancel = func() error { killTree(cmd); return nil }
	cmd.WaitDelay = 2 * time.Second
	terminal, err := pty.Start(cmd)
	if err != nil {
		return errors.New(label + ": could not open a private terminal")
	}
	defer terminal.Close()
	wait := make(chan error, 1)
	go func() {
		wait <- cmd.Wait()
		_ = terminal.Close()
	}()
	written := answerPassword(terminal, password)
	select {
	case err := <-wait:
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !written {
			return errors.New(label + ": the Apple tool did not present a password prompt")
		}
		if err != nil {
			return errors.New(label + " failed")
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

var passwordPrompt = regexp.MustCompile(`(?i)password[^\r\n:]{0,140}: *$`)

func answerPassword(terminal *os.File, password string) bool {
	var read [512]byte
	var line []byte
	written := false
	for {
		n, err := terminal.Read(read[:])
		if n > 0 && !written {
			line = append(line, read[:n]...)
			if i := bytes.LastIndexAny(line, "\r\n"); i >= 0 {
				line = line[i+1:]
			}
			// Wait until the secure prompt is printed. Some terminal
			// password readers flush pending input when disabling echo.
			if passwordPrompt.Match(line) {
				input := append([]byte(password), '\n')
				_, writeErr := terminal.Write(input)
				clear(input)
				if writeErr != nil {
					return false
				}
				written = true
			}
			if len(line) > 512 {
				line = line[len(line)-512:]
			}
		}
		if err != nil {
			return written
		}
	}
}
