package core

import (
	"context"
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
	Tag          gitx.TagSnapshot
	Target       string // HEAD shown in the confirmation, shared by the tag and release.
	Release      forge.Release
	Account      forge.Account
	Slug         string
	Origin       string
	recoveryPath string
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
	if p.Origin == "" || p.Slug == "" || p.Account.ID == "" {
		return nil, errors.New("connect an account for origin to recreate the tag and release")
	}
	if p.Account.Kind == forge.Bitbucket {
		return nil, forge.ErrNoReleases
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
	if err != nil || p.Release.ID != "" {
		return rs, err
	}
	// A previous attempt may have deleted the release before publishing failed.
	return rs, p.loadRecovery(filepath.Dir(w.StatePath()))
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
	if tag != p.Tag || p.recoveryPath != fresh.recoveryPath || !sameRelease(p.Release, fresh.Release) {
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
	request := p.newRelease()
	if p.Release.ID == "" && p.recoveryPath == "" && tag.Object != tag.Commit {
		request.Notes, _, err = gitx.TagAnnotation(ctx, dir, backup)
		if err != nil {
			return forge.Release{}, err
		}
	}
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
	file := p.recoveryPath
	// A retry can include another fix. Keep the saved details associated
	// with the new commit even if that release request also fails.
	if p.Release.ID != "" || (p.Recovered() && p.Target != tag.Commit) {
		file, err = p.backup(filepath.Dir(w.StatePath()))
		if err != nil {
			return forge.Release{}, fmt.Errorf("saving release details: %w", err)
		}
		if p.Recovered() {
			_ = os.Remove(p.recoveryPath)
		}
	}
	if tag.Remote && p.Release.ID != "" {
		if err := rs.DeleteRelease(ctx, p.Slug, p.Release.ID); err != nil {
			return forge.Release{}, fmt.Errorf("deleting release: %w. Copy saved at %s", err, file)
		}
	}
	tagErr := gitx.RecreateTag(ctx, dir, p.Origin, tag, object)
	recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()
	var localErr error
	if tagErr != nil {
		keepRef = true
		if p.Release.ID == "" || !tag.Remote {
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
	} else if tag.Local {
		// A concurrent edit to the local tag must not prevent recreating
		// the release for the tag we have already published.
		localErr = gitx.ReplaceLocalTag(recovery, dir, tag, object)
	}
	// A draft may have existed without a tag on origin. Keep it until the
	// first push succeeds so a refused push never deletes the draft.
	if !tag.Remote && p.Release.ID != "" {
		if err := rs.DeleteRelease(recovery, p.Slug, p.Release.ID); err != nil {
			return forge.Release{}, fmt.Errorf("tag published, deleting release: %w. Copy saved at %s", errors.Join(localErr, err), file)
		}
	}
	created, err := rs.CreateRelease(recovery, p.Slug, request)
	if err == nil && created.ID == "" {
		// An empty 2xx response alone cannot confirm both halves succeeded.
		created, err = forge.ReleaseForTag(recovery, rs, p.Slug, tag.Name)
	}
	if err == nil && (created.ID == "" || created.Tag != tag.Name || (p.Account.Kind != forge.GitLab && created.ID == p.Release.ID)) {
		err = errors.New("the host did not confirm the new release")
	}
	if err != nil {
		err = errors.Join(tagErr, localErr, err)
		if file == "" {
			return forge.Release{}, fmt.Errorf("tag published, creating release: %w", err)
		}
		return forge.Release{}, fmt.Errorf("recreating release: %w. Retry Recreate to reuse the details saved at %s", err, file)
	}
	if file != "" {
		_ = os.Remove(file)
	}
	if tagErr != nil {
		return created, fmt.Errorf("%w. Release restored", tagErr)
	}
	return created, localErr
}
