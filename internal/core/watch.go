package core

import (
	"time"

	"orchard/internal/gitx"
)

// watchChange is what the watcher saw move in one repository.
type watchChange struct {
	id string
	// refs is set when refs, HEAD, stashes or remotes moved; otherwise
	// only the index did.
	refs bool
}

type watchState struct {
	reader gitx.FingerprintReader
	last   gitx.Fingerprint
}

const (
	// watchEvery is how often git metadata is checked: a stat of a few
	// files per repository, no git process.
	watchEvery = 2 * time.Second
	// activeEvery is how often the repository on screen has its status
	// read, which is what notices files edited in the work tree.
	activeEvery = 4 * time.Second
	// allEvery is how often every repository's status is read, for the
	// work-tree counts in the list.
	allEvery = 30 * time.Second
)

// StartWatching keeps statuses current with changes made outside
// Orchard. Git metadata of every repository is checked every couple of
// seconds off the UI thread; a moved ref, HEAD, stash or remote reloads
// its status and bumps its revision, and a rewritten index reloads its
// status. The active repository is checked every few seconds for edits
// in the work tree, and every repository is checked
// every half a minute. Nothing touches the network, and the UI only
// hears from the watcher when there is something to do.
func (w *Workspace) StartWatching() {
	go func() {
		ticker := time.NewTicker(watchEvery)
		defer ticker.Stop()
		last := map[string]*watchState{}
		lastActive, lastAll := time.Now(), time.Now()
		for {
			select {
			case <-w.ctx.Done():
				return
			case now := <-ticker.C:
				changes := w.scan(last)
				w.pathsMu.Lock()
				active, anyRepos := w.activeID, len(w.paths) > 0
				w.pathsMu.Unlock()
				refreshActive := active != "" && now.Sub(lastActive) >= activeEvery
				refreshAll := anyRepos && now.Sub(lastAll) >= allEvery
				if refreshActive {
					lastActive = now
				}
				if refreshAll {
					lastAll = now
				}
				if len(changes) > 0 || refreshActive || refreshAll {
					if !refreshActive {
						active = ""
					}
					w.post(func() { w.noticeChanges(changes, active, refreshAll) })
				}
			}
		}
	}()
}

// scan reads every tracked repository's fingerprint and reports those
// that moved since last, which it updates. A repository seen for the
// first time is only remembered.
func (w *Workspace) scan(last map[string]*watchState) []watchChange {
	paths := w.watched()
	var changes []watchChange
	for id, path := range paths {
		state, known := last[id]
		if !known {
			state = &watchState{}
			last[id] = state
		}
		before := state.last
		print := state.reader.Read(path)
		state.last = print
		switch {
		case !known:
		case before.Refs != print.Refs:
			changes = append(changes, watchChange{id: id, refs: true})
		case before.Index != print.Index:
			changes = append(changes, watchChange{id: id})
		}
	}
	for id := range last {
		if _, ok := paths[id]; !ok {
			delete(last, id)
		}
	}
	return changes
}

// noticeChanges reloads what moved, the active repository, and with all
// every repository. Repositories busy with an operation are left to it:
// it refreshes them when it finishes.
func (w *Workspace) noticeChanges(changes []watchChange, active string, all bool) {
	done := map[string]bool{}
	for _, c := range changes {
		if r := w.repos[c.id]; r != nil && r.Busy == "" {
			w.refresh(c.id, c.refs, c.refs)
			done[c.id] = true
		}
	}
	for id, r := range w.repos {
		if !done[id] && r.Busy == "" && (all || id == active) {
			w.refresh(id, false, false)
		}
	}
}

// watched returns a read-only snapshot of tracked paths by ID.
func (w *Workspace) watched() map[string]string {
	w.pathsMu.Lock()
	defer w.pathsMu.Unlock()
	// notePaths replaces the whole map and never mutates a published one.
	return w.paths
}

// notePaths updates the watcher's copy of the paths after repositories
// are added or removed. It runs on the UI goroutine.
func (w *Workspace) notePaths() {
	paths := make(map[string]string, len(w.repos))
	for id, r := range w.repos {
		paths[id] = r.Path
	}
	w.pathsMu.Lock()
	w.paths = paths
	w.pathsMu.Unlock()
}
