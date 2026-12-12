package env

import (
	"time"

	"orchard/internal/core"
)

// HostedEvery is how often data from a hosting service (pull requests,
// releases, CI runs) reloads on its own while its tab is open.
const HostedEvery = time.Minute

// Freshness tells a view when to reload without being asked: when the
// repository's revision moved since the last load, and, for data that
// lives on a server, when a while has passed.
type Freshness struct {
	revision int
	at       time.Time
}

// Mark records a load of r's data.
func (f *Freshness) Mark(r *core.RepoState) {
	if r != nil {
		f.revision, f.at = r.Revision, time.Now()
	}
}

// Stale reports whether r's data needs loading again; every is how old
// it may grow, or 0 for data that only changes with the repository.
func (f *Freshness) Stale(r *core.RepoState, every time.Duration) bool {
	if r == nil {
		return false
	}
	return r.Revision != f.revision || (every > 0 && time.Since(f.at) >= every)
}
