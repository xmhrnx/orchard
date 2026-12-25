package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"orchard/internal/forge"
	"orchard/internal/gitx"
)

type releaseRecovery struct {
	Host, Repository string
	Tag              gitx.TagSnapshot
	Release          forge.NewRelease
}

// Recovered reports whether the next release uses a saved copy.
func (p Recreation) Recovered() bool { return p.recoveryPath != "" }

// loadRecovery prefers the newest matching copy after a failed recreation.
// Never reuse a different repository's notes or a previous use of a version.
func (p *Recreation) loadRecovery(dir string) error {
	p.recoveryPath = ""
	p.tagPublished = false
	p.Release = forge.Release{Tag: p.Tag.Name, Name: p.Tag.Name}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var newest time.Time
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasPrefix(entry.Name(), "release-recovery-") || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.ModTime().After(newest) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		var saved releaseRecovery
		if err != nil || json.Unmarshal(data, &saved) != nil || saved.Host != p.Account.Host || saved.Repository != p.Slug {
			continue
		}
		r := saved.Release
		if r.Tag != p.Tag.Name || saved.Tag.Name != p.Tag.Name || (r.Target != p.Tag.Commit && saved.Tag.Object != p.Tag.Object) {
			continue
		}
		newest, p.recoveryPath = info.ModTime(), path
		p.tagPublished = r.Target == p.Tag.Commit && saved.Tag.Commit != p.Tag.Commit
		p.Release = forge.Release{Tag: r.Tag, Name: r.Name, Notes: r.Notes, Draft: r.Draft, Prerelease: r.Prerelease, Published: r.ScheduledFor}
	}
	return nil
}

func (p Recreation) backup(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "release-recovery-*.json")
	if err != nil {
		return "", err
	}
	data := releaseRecovery{p.Account.Host, p.Slug, p.Tag, p.newRelease()}
	err = json.NewEncoder(f).Encode(data)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
