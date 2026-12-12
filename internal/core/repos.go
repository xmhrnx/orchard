package core

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"orchard/internal/gitx"
	"orchard/internal/store"
	"orchard/internal/trash"
)

// AddPaths starts tracking folders. Each is resolved to the root of its
// work tree; folders that are not repositories are reported in err.
// done runs on the UI goroutine with how many were newly added.
func (w *Workspace) AddPaths(paths []string, done func(added int, err error)) {
	go func() {
		var roots []string
		var errs []error
		for _, p := range paths {
			root, err := gitx.TopLevel(w.ctx, p)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", filepath.Base(p), err))
				continue
			}
			roots = append(roots, root)
		}
		w.post(func() {
			added := w.track(roots)
			err := errors.Join(errs...)
			if added > 0 {
				err = errors.Join(err, w.save())
			}
			if done != nil {
				done(added, err)
			}
		})
	}()
}

// track adds roots not tracked yet and refreshes them.
func (w *Workspace) track(roots []string) int {
	var ids []string
	for _, root := range roots {
		id := repoID(root)
		if _, ok := w.repos[id]; ok {
			continue
		}
		w.repos[id] = &RepoState{Repo: store.Repo{ID: id, Path: root, Name: filepath.Base(root), AddedAt: time.Now()}}
		ids = append(ids, id)
	}
	w.notePaths()
	w.Refresh(ids...)
	return len(ids)
}

// Scan finds repositories under root without adding them.
func (w *Workspace) Scan(root string, done func(found []string, err error)) {
	depth := w.state.Settings.ScanDepth
	go func() {
		found, err := gitx.Discover(w.ctx, root, depth)
		w.post(func() {
			var fresh []string
			for _, p := range found {
				if _, ok := w.repos[repoID(p)]; !ok {
					fresh = append(fresh, p)
				}
			}
			done(fresh, err)
		})
	}()
}

// Remove stops tracking repositories. Files on disk are left alone.
func (w *Workspace) Remove(ids ...string) error {
	for _, id := range ids {
		delete(w.repos, id)
	}
	w.notePaths()
	return w.save()
}

// SetPinned pins or unpins a repository to the top of the list.
func (w *Workspace) SetPinned(id string, pinned bool) error {
	r := w.repos[id]
	if r == nil {
		return nil
	}
	r.Pinned = pinned
	return w.save()
}

// SetGroup files repositories under a group; "" ungroups them.
func (w *Workspace) SetGroup(group string, ids ...string) error {
	for _, id := range ids {
		if r := w.repos[id]; r != nil {
			r.Group = group
		}
	}
	return w.save()
}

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

// SetBuildTargets remembers which targets Build builds for a repository.
func (w *Workspace) SetBuildTargets(id string, targets []string) error {
	r := w.repos[id]
	if r == nil {
		return nil
	}
	r.BuildTargets = append([]string(nil), targets...)
	return w.save()
}

// Trash moves repositories' folders to the system trash and stops
// tracking the ones that went. done runs on the UI goroutine with how
// many were trashed.
func (w *Workspace) Trash(ids []string, done func(trashed int, err error)) {
	type target struct{ id, path string }
	var targets []target
	for _, id := range ids {
		if r := w.repos[id]; r != nil && r.Busy == "" {
			r.Busy = "Deleting"
			targets = append(targets, target{id, r.Path})
		}
	}
	go func() {
		var gone []string
		var errs []error
		for _, t := range targets {
			if err := trash.Move(t.path); err != nil {
				errs = append(errs, err)
				continue
			}
			gone = append(gone, t.id)
		}
		w.post(func() {
			for _, t := range targets {
				if r := w.repos[t.id]; r != nil {
					r.Busy = ""
				}
			}
			err := errors.Join(errs...)
			if len(gone) > 0 {
				err = errors.Join(err, w.Remove(gone...))
			}
			done(len(gone), err)
		})
	}()
}

// moved reports whether a status change means the history may differ:
// a new HEAD or branch, or new incoming or outgoing commits.
func moved(before, after gitx.Status) bool {
	return before.Head != after.Head || before.Branch != after.Branch ||
		before.Ahead != after.Ahead || before.Behind != after.Behind
}
