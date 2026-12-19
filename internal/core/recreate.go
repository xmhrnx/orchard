package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"orchard/internal/forge"
	"orchard/internal/gitx"
)

// Recreation holds what the user is asked to replace. No credentials or
// remote URLs go into the recovery file.
type Recreation struct {
	Tag     gitx.TagSnapshot
	Target  string // HEAD shown in the confirmation, shared by the tag and release.
	Release forge.Release
	Account forge.Account
	Slug    string
	Origin  string
}

func (p Recreation) newRelease() forge.NewRelease {
	r := p.Release
	req := forge.NewRelease{
		Tag: r.Tag, Name: r.Name, Notes: r.Notes, Target: p.Target,
		Draft: r.Draft, Prerelease: r.Prerelease,
	}
	if p.Account.Kind == forge.GitLab && r.Prerelease {
		req.ScheduledFor = r.Published
	}
	return req
}

// PrepareRecreation reads the exact object and release before confirmation.
func (w *Workspace) PrepareRecreation(ctx context.Context, dir, origin, name string, acc forge.Account, slug string) (Recreation, error) {
	tag, err := gitx.SnapshotTag(ctx, dir, origin, name)
	if err != nil {
		return Recreation{}, err
	}
	target, err := gitx.HeadCommit(ctx, dir)
	if err != nil {
		return Recreation{}, err
	}
	p := Recreation{Tag: tag, Target: target, Account: acc, Slug: slug, Origin: origin}
	_, err = w.readRelease(ctx, &p)
	return p, err
}

func (w *Workspace) readRelease(ctx context.Context, p *Recreation) (forge.Releases, error) {
	if !p.Tag.Remote || p.Account.ID == "" || p.Account.Kind == forge.Bitbucket {
		return nil, nil
	}
	c, err := w.Client(p.Account)
	if err != nil {
		return nil, err
	}
	rs, ok := forge.ReleasesOf(c)
	if !ok {
		return nil, forge.ErrNoReleases
	}
	p.Release, err = forge.ReleaseForTag(ctx, rs, p.Slug, p.Tag.Name)
	return rs, err
}

func sameRelease(a, b forge.Release) bool {
	return a.ID == b.ID && a.Tag == b.Tag && a.Name == b.Name &&
		a.Notes == b.Notes && a.Target == b.Target &&
		a.Draft == b.Draft && a.Prerelease == b.Prerelease &&
		a.Published.Equal(b.Published) && a.Created.Equal(b.Created) &&
		slices.EqualFunc(a.Assets, b.Assets, func(x, y forge.ReleaseAsset) bool {
			return x.Name == y.Name && x.Size == y.Size && x.URL == y.URL
		})
}

// Recreate revalidates the confirmation, pins the tag and saves a private
// recovery copy before the first delete. It never regenerates release notes.
func (w *Workspace) Recreate(ctx context.Context, dir string, p Recreation) (forge.Release, error) {
	fresh := p
	rs, err := w.readRelease(ctx, &fresh)
	if err != nil {
		return forge.Release{}, err
	}
	tag, err := gitx.SnapshotTag(ctx, dir, p.Origin, p.Tag.Name)
	if err != nil {
		return forge.Release{}, err
	}
	if tag != p.Tag || !sameRelease(p.Release, fresh.Release) {
		return forge.Release{}, errors.New("tag or release changed since confirmation. Reload and try again")
	}
	backup, err := gitx.PinTag(ctx, dir, tag)
	if err != nil {
		return forge.Release{}, err
	}
	keepRef := false
	defer func() {
		if !keepRef {
			_ = gitx.UnpinTag(context.WithoutCancel(ctx), dir, backup, tag)
		}
	}()
	object, err := gitx.ReplacementObject(ctx, dir, backup, tag, p.Target)
	if err != nil {
		return forge.Release{}, fmt.Errorf("preparing the new tag: %w", err)
	}
	head, err := gitx.HeadCommit(ctx, dir)
	if err != nil {
		return forge.Release{}, err
	}
	if head != p.Target {
		return forge.Release{}, errors.New("HEAD changed since confirmation. Recreate again to use the latest commit")
	}
	var file string
	if p.Release.ID != "" {
		file, err = p.backup(filepath.Dir(w.StatePath()))
		if err != nil {
			return forge.Release{}, fmt.Errorf("saving release details: %w", err)
		}
		if err := rs.DeleteRelease(ctx, p.Slug, p.Release.ID); err != nil {
			return forge.Release{}, fmt.Errorf("deleting release: %w. Copy saved at %s", err, file)
		}
	}
	tagErr := gitx.RecreateTag(ctx, dir, p.Origin, tag, object)
	recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()
	request := p.newRelease()
	var localErr error
	if tagErr != nil {
		keepRef = true
		if file == "" {
			return forge.Release{}, fmt.Errorf("%w. Original tag saved at %s", tagErr, backup)
		}
		// If deletion was refused but the original tag remains, put the
		// release back. Never attach the notes to somebody else's new tag.
		current, checkErr := gitx.SnapshotTag(recovery, dir, p.Origin, tag.Name)
		if checkErr != nil || !current.Remote || current.Object != tag.Object {
			return forge.Release{}, fmt.Errorf("%w. Original tag saved at %s, release at %s", tagErr, backup, file)
		}
		keepRef = false
		request.Target = p.Release.Target
	} else if tag.Remote && tag.Local {
		// A concurrent edit to the local tag must not prevent recreating
		// the release for the tag we have already published.
		localErr = gitx.ReplaceLocalTag(recovery, dir, tag, object)
	}
	if file == "" {
		return forge.Release{}, localErr
	}
	created, err := rs.CreateRelease(recovery, p.Slug, request)
	if err != nil {
		return forge.Release{}, fmt.Errorf("recreating release: %w. Copy saved at %s", errors.Join(tagErr, localErr, err), file)
	}
	_ = os.Remove(file)
	if tagErr != nil {
		return created, fmt.Errorf("%w. Release restored", tagErr)
	}
	return created, localErr
}

func (p Recreation) backup(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "release-recovery-*.json")
	if err != nil {
		return "", err
	}
	data := struct {
		Host, Repository string
		Tag              gitx.TagSnapshot
		Release          forge.NewRelease
	}{p.Account.Host, p.Slug, p.Tag, p.newRelease()}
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
