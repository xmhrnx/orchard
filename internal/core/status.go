package core

import (
	"context"
	"time"

	"orchard/internal/gitx"
)

// SetActiveRepo selects the repository that needs individual changed paths.
// Like Refresh, this runs on the UI thread. The watcher reads the ID under
// pathsMu so it can skip waking the UI when the overview is idle.
func (w *Workspace) SetActiveRepo(id string) {
	if id == w.activeID {
		return
	}
	if old := w.repos[w.activeID]; old != nil {
		old.Status = old.Status.Summary()
	}
	w.pathsMu.Lock()
	w.activeID = id
	w.pathsMu.Unlock()
}

// Refresh re-reads the status of repositories; no IDs refreshes all.
// What follows an operation counts as a possible change to history.
func (w *Workspace) Refresh(ids ...string) {
	if len(ids) == 0 {
		for id := range w.repos {
			ids = append(ids, id)
		}
	}
	for _, id := range ids {
		w.refresh(id, false, true)
	}
}

// refresh reads one repository's status. With bump the revision goes
// up even when HEAD and the counts stay put: tags, stashes or remotes
// moved. A read already running is followed by one more instead.
func (w *Workspace) refresh(id string, bump, readOrigin bool) {
	r := w.repos[id]
	if r == nil {
		return
	}
	if r.reading {
		r.again, r.bump = true, r.bump || bump
		return
	}
	r.reading = true
	path, origin := r.Path, r.Origin
	post := w.postSummary
	readStatus := gitx.ReadSummary
	if id == w.activeID {
		readStatus = gitx.ReadStatus
		post = w.post
	}
	readOrigin = readOrigin || !r.Loaded
	go func() {
		select {
		case w.statusSlots <- struct{}{}:
			defer func() { <-w.statusSlots }()
		case <-w.ctx.Done():
			return
		}
		ctx, cancel := context.WithTimeout(w.ctx, 30*time.Second)
		defer cancel()
		st, err := readStatus(ctx, path)
		if readOrigin {
			origin = gitx.OriginURL(ctx, path)
		}
		post(func() {
			if w.repos[id] != r {
				return
			}
			r.reading = false
			if err == nil && (bump || moved(r.Status, st)) {
				r.Revision++
			}
			if err == nil || !r.Loaded {
				if err != nil || id != w.activeID {
					st = st.Summary()
				}
				r.Status, r.Origin = st, origin
			}
			r.Loaded = true
			r.Checked++
			w.creds.assign(r.Path, origin, w.state.Accounts)
			if r.Busy == "" {
				r.Err = err
			}
			if r.again {
				again := r.bump
				r.again, r.bump = false, false
				w.refresh(id, again, true)
			}
		})
	}()
}

// postSummary batches status results from background repositories. A burst
// of results should produce one frame, not a redraw per repository.
func (w *Workspace) postSummary(apply func()) {
	w.statusMu.Lock()
	defer w.statusMu.Unlock()
	w.pendingStatuses = append(w.pendingStatuses, apply)
	if len(w.pendingStatuses) == 1 {
		time.AfterFunc(80*time.Millisecond, func() {
			if w.ctx.Err() != nil {
				return
			}
			w.post(func() {
				w.statusMu.Lock()
				batch := w.pendingStatuses
				w.pendingStatuses = nil
				w.statusMu.Unlock()
				for _, fn := range batch {
					fn()
				}
			})
		})
	}
}

// moved reports whether a status change means the history may differ:
// a new HEAD or branch, or new incoming or outgoing commits.
func moved(before, after gitx.Status) bool {
	return before.Head != after.Head || before.Branch != after.Branch ||
		before.Ahead != after.Ahead || before.Behind != after.Behind
}
