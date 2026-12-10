package tasks

import (
	"context"
	"testing"
	"time"
)

func TestStopCancelsJobAndWaitsForCleanup(t *testing.T) {
	r := NewRunner(nil)
	started, cleaned := make(chan struct{}), make(chan struct{})
	task := r.StartJob("repo", t.TempDir(), "sign", "Sign", func(ctx context.Context, j *Job) error {
		defer close(cleaned)
		j.Log("Preparing signing materials")
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("job did not start")
	}
	r.StopAll()
	select {
	case <-cleaned:
	default:
		t.Fatal("StopAll returned before signing cleanup")
	}
	if task.State() != Stopped {
		t.Fatalf("state = %v, want Stopped", task.State())
	}
}
