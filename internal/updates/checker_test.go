package updates

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestDailyChecksAndOptOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := make(chan func(), 4)
		var results int
		c := New(func(f func()) { queue <- f }, func(r Release, err error, manual bool) {
			results++
			if manual || (err != nil) != (results == 1) {
				t.Fatalf("unexpected result %v, manual=%v", err, manual)
			}
		})
		defer c.Stop()
		calls := 0
		c.fetch = func(ctx context.Context) (Release, error) {
			calls++
			if calls == 1 {
				return Release{}, errors.New("offline")
			}
			return Release{Tag: "v2.0.0"}, nil
		}
		c.SetAutomatic(false)
		time.Sleep(25 * time.Hour)
		if len(queue) != 0 || c.Checking() {
			t.Fatal("checked by default")
		}
		c.SetAutomatic(true)
		(<-queue)()
		time.Sleep(23 * time.Hour)
		if len(queue) != 0 {
			t.Fatal("checked early")
		}
		time.Sleep(time.Hour)
		(<-queue)()
		(<-queue)()
		if results != 2 || c.Checking() {
			t.Fatalf("got %d results", results)
		}
		c.SetAutomatic(false)
		time.Sleep(48 * time.Hour)
		if len(queue) != 0 {
			t.Fatal("checked after opting out")
		}
	})
}

func TestManualJoinsBackgroundRequest(t *testing.T) {
	queue := make(chan func(), 2)
	var manual bool
	c := New(func(f func()) { queue <- f }, func(_ Release, _ error, m bool) { manual = m })
	defer c.Stop()
	c.fetch = func(context.Context) (Release, error) { return Release{Tag: "v1.0.0"}, nil }
	c.SetAutomatic(true)
	queued := <-queue
	first := c.active
	c.Check()
	c.Check()
	c.SetAutomatic(false)
	if c.active != first {
		t.Fatal("manual request was duplicated or cancelled")
	}
	queued()
	if !manual || c.Checking() || c.timer != nil {
		t.Fatal("lost manual result or rescheduled after opt out")
	}
}

func TestStopIgnoresStaleResponses(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		queue := make(chan func(), 1)
		c := New(func(f func()) { queue <- f }, func(Release, error, bool) { t.Fatal("late notification") })
		c.fetch = func(ctx context.Context) (Release, error) {
			<-ctx.Done()
			return Release{}, ctx.Err()
		}
		c.SetAutomatic(true)
		if shutdown {
			c.Stop()
		} else {
			c.SetAutomatic(false)
		}
		(<-queue)()
		if c.Checking() || c.timer != nil {
			t.Fatal("still running after cancellation")
		}
	}
}

func TestPendingPackageRetriesAreBounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := make(chan func(), 1)
		c := New(func(f func()) { queue <- f }, func(Release, error, bool) {})
		defer c.Stop()
		c.fetch = func(context.Context) (Release, error) { return Release{Tag: "v2.0.0", Pending: true}, nil }
		c.SetAutomatic(true)
		(<-queue)()
		for range 3 {
			time.Sleep(30 * time.Minute)
			(<-queue)()
			(<-queue)()
		}
		time.Sleep(23 * time.Hour)
		if len(queue) != 0 {
			t.Fatal("kept retrying instead of returning to daily checks")
		}
		time.Sleep(time.Hour)
		(<-queue)()
		(<-queue)()
	})
}
