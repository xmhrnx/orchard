package tag

import (
	"context"
	"slices"
	"sort"
	"strings"

	"orchard/internal/core"
	"orchard/internal/gitx"
)

// tagEntry is a tag and where it exists: here, on origin, or both.
// Differs marks a name used on both sides for different commits.
type tagEntry struct {
	gitx.Tag
	Local   bool
	Remote  bool
	Differs bool
}

// Open loads a repository's tags.
func (v *View) Open(r *core.RepoState) {
	v.recreate.Reset()
	if v.repo == nil || v.repo.ID != r.ID {
		v.sel.Clear()
		v.local, v.remote, v.tags = nil, nil, nil
		v.prompt.Close()
		v.confirm.Close()
	}
	v.repo = r
	v.load()
}

// hasOrigin reports whether there is a server to compare with.
func (v *View) hasOrigin() bool { return v.repo != nil && v.repo.Origin != "" }

// load reads the local tags at once and origin's in the background,
// since asking the server takes a moment.
func (v *View) load() {
	load := v.loads.Next()
	path, repoID := v.repo.Path, v.repo.ID
	v.revision = v.repo.Revision
	core.Query(v.env.WS, func(ctx context.Context) ([]gitx.Tag, error) {
		return gitx.Tags(ctx, path)
	}, func(tags []gitx.Tag, err error) {
		if !v.loads.Current(load) || v.repo == nil || v.repo.ID != repoID {
			return
		}
		v.env.Fail("Loading tags", err)
		v.local = tags
		v.merge()
	})
	if !v.hasOrigin() {
		v.remote, v.remoteErr, v.checking = nil, nil, false
		return
	}
	v.checking = true
	core.Query(v.env.WS, func(ctx context.Context) ([]gitx.RemoteTag, error) {
		return gitx.RemoteTags(ctx, path, "origin")
	}, func(tags []gitx.RemoteTag, err error) {
		if !v.loads.Current(load) || v.repo == nil || v.repo.ID != repoID {
			return
		}
		v.checking, v.remoteErr = false, err
		if err == nil {
			v.remote = tags
		}
		v.merge()
	})
}

// compared reports whether origin's tags are known.
func (v *View) compared() bool { return v.hasOrigin() && v.remoteErr == nil && v.remote != nil }

// merge combines local and origin tags: tags only on origin come first,
// then local tags newest first.
func (v *View) merge() {
	onOrigin := map[string]gitx.RemoteTag{}
	for _, r := range v.remote {
		onOrigin[r.Name] = r
	}
	here := map[string]bool{}
	var entries []tagEntry
	for _, t := range v.local {
		here[t.Name] = true
		r, remote := onOrigin[t.Name]
		e := tagEntry{Tag: t, Local: true, Remote: remote || !v.compared()}
		e.Differs = remote && r.Commit != t.Hash
		entries = append(entries, e)
	}
	var remoteOnly []tagEntry
	for _, r := range v.remote {
		if !here[r.Name] {
			remoteOnly = append(remoteOnly, tagEntry{Tag: gitx.Tag{Name: r.Name, Hash: r.Commit}, Remote: true})
		}
	}
	sort.Slice(remoteOnly, func(i, j int) bool { return remoteOnly[i].Name > remoteOnly[j].Name })
	v.tags = slices.Concat(remoteOnly, entries)
	names := make([]string, len(v.tags))
	for i, t := range v.tags {
		names[i] = t.Name
	}
	v.sel.Retain(names)
}

func (v *View) shownNames() []string {
	names := make([]string, len(v.shown))
	for i, t := range v.shown {
		names[i] = t.Name
	}
	return names
}

func (v *View) filter() {
	q := strings.ToLower(v.search.Query())
	v.shown = v.shown[:0]
	for _, t := range v.tags {
		if q == "" || strings.Contains(strings.ToLower(t.Name), q) {
			v.shown = append(v.shown, t)
		}
	}
	v.selectAll.SetChecked(v.sel.AllOf(v.shownNames()))
}
