package tasks

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPasswordPromptUsesTerminalWithoutLoggingInput(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("test needs a Unix terminal")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("shell unavailable")
	}
	r := NewRunner(nil)
	const password = "mock-terminal-password"
	task := r.StartJob("repo", t.TempDir(), "sign", "Sign", func(_ context.Context, j *Job) error {
		return j.RunWithPassword("Fill private prompt", sh, []string{"-c", `
			printf 'App-specific password for your Apple ID: ' >/dev/tty
			IFS= read -r input </dev/tty || exit 1
			[ "${#input}" -eq 22 ] || exit 2
			printf '%s\n' "$input"
		`}, password)
	})
	select {
	case <-task.done:
	case <-time.After(5 * time.Second):
		task.Stop()
		t.Fatal("password prompt did not complete")
	}
	s := task.Snapshot()
	if s.State != Succeeded {
		t.Fatalf("private prompt failed: %v", s.Err)
	}
	for _, l := range s.Lines {
		if strings.Contains(l.Text, password) || strings.Contains(l.Text, "App-specific password") {
			t.Fatal("private prompt or input leaked into task output")
		}
	}
}
