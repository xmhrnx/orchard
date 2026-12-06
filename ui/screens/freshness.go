package screens

import (
	"time"

	"orchard/internal/core"
)

// hostedEvery is how often data from a hosting service (pull requests,
// releases, CI runs) reloads on its own while its tab is open.
const hostedEvery = time.Minute

// freshness tells a view when to reload without being asked: when the
// repository's revision moved since the last load, and, for data that
// lives on a server, when a while has passed.
type freshness struct {
	revision int
	at       time.Time
}

// mark records a load of r's data.
func (f *freshness) mark(r *core.RepoState) {
	if r != nil {
		f.revision, f.at = r.Revision, time.Now()
	}
}

// stale reports whether r's data needs loading again; every is how old
// it may grow, or 0 for data that only changes with the repository.
func (f *freshness) stale(r *core.RepoState, every time.Duration) bool {
	if r == nil {
		return false
	}
	return r.Revision != f.revision || (every > 0 && time.Since(f.at) >= every)
}
