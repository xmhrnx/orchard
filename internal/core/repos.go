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

// Refresh re-reads the status of repositories; no IDs refreshes all.
func (w *Workspace) Refresh(ids ...string) {
	if len(ids) == 0 {
		for id := range w.repos {
			ids = append(ids, id)
		}
	}
	for _, id := range ids {
		r := w.repos[id]
		if r == nil {
			continue
		}
		path := r.Path
		go func() {
			ctx, cancel := context.WithTimeout(w.ctx, 30*time.Second)
			defer cancel()
			st, err := gitx.ReadStatus(ctx, path)
			origin := gitx.OriginURL(ctx, path)
			w.post(func() {
				if r := w.repos[id]; r != nil {
					if moved(r.Status, st) {
						r.Revision++
					}
					r.Status, r.Origin, r.Loaded = st, origin, true
					w.creds.assign(r.Path, origin, w.state.Accounts)
					if r.Busy == "" {
						r.Err = err
					}
				}
			})
		}()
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
