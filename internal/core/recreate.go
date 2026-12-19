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
	Target       string // Commit shared by the tag and release.
	Source       string // Live origin branch or local HEAD shown in the confirmation.
	Release      forge.Release
	Account      forge.Account
	Slug         string
	Origin       string
	recoveryPath string
	tagPublished bool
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
	p := Recreation{Tag: tag, Account: acc, Slug: slug, Origin: origin}
	if _, err := w.readRelease(ctx, &p); err != nil {
		return Recreation{}, err
	}
	err = p.resolveTarget(ctx, dir)
	return p, err
}

// FinishRelease only applies when an earlier attempt already moved the tag
// to a new commit but the release API failed. Never push that tag again.
func (p Recreation) FinishRelease() bool {
	return p.tagPublished && p.Tag.Remote && p.Target == p.Tag.Commit
}

func (p *Recreation) resolveTarget(ctx context.Context, dir string) error {
	target, source, err := gitx.ReleaseCommit(ctx, dir, p.Tag)
	if err != nil {
		return err
	}
	p.Target, p.Source = target, source
	if target == p.Tag.Commit && !p.FinishRelease() {
		return fmt.Errorf("%s already points to %s. Commit the fix or select a branch with a newer commit", p.Tag.Name, target[:min(10, len(target))])
	}
	return nil
}

func (p Recreation) checkTarget(ctx context.Context, dir string) error {
	confirmed := p.Target
	if err := p.resolveTarget(ctx, dir); err != nil {
		return err
	}
	if p.Target != confirmed {
		return errors.New("the latest commit changed since confirmation. Recreate again to confirm it")
	}
	return nil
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
	if tag != p.Tag || p.recoveryPath != fresh.recoveryPath || p.tagPublished != fresh.tagPublished || !sameRelease(p.Release, fresh.Release) {
		return forge.Release{}, errors.New("tag or release changed since confirmation. Reload and try again")
	}
	if p.FinishRelease() {
		if err := p.checkTarget(ctx, dir); err != nil {
			return forge.Release{}, err
		}
		return p.publish(ctx, dir, rs, p.newRelease(), p.recoveryPath, nil, nil)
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
	if err := p.checkTarget(ctx, dir); err != nil {
		return forge.Release{}, err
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
	return p.publish(recovery, dir, rs, request, file, tagErr, localErr)
}

func (p Recreation) publish(ctx context.Context, dir string, rs forge.Releases, request forge.NewRelease, file string, tagErr, localErr error) (forge.Release, error) {
	commit := p.Target
	if tagErr != nil {
		commit = p.Tag.Commit // Restoring the release after a refused tag deletion.
	}
	var created forge.Release
	err := gitx.VerifyPublishedTag(ctx, dir, p.Origin, p.Tag.Name, commit)
	if err == nil {
		created, err = rs.CreateRelease(ctx, p.Slug, request)
	}
	if err == nil && created.ID == "" {
		// An empty 2xx response alone cannot confirm both halves succeeded.
		created, err = forge.ReleaseForTag(ctx, rs, p.Slug, p.Tag.Name)
	}
	if err == nil && (created.ID == "" || created.Tag != p.Tag.Name || (p.Account.Kind != forge.GitLab && created.ID == p.Release.ID)) {
		err = errors.New("the host did not confirm the new release")
	}
	if err == nil && p.Account.Kind == forge.GitLab && created.Target != "" && created.Target != commit {
		err = errors.New("GitLab reported a different commit for the release")
	}
	if err != nil {
		err = errors.Join(tagErr, localErr, err)
		if file == "" {
			return forge.Release{}, fmt.Errorf("publishing release: %w", err)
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
