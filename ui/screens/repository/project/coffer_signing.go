package project

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"orchard/internal/coffer"
	"orchard/internal/core"
	"orchard/internal/signing"
	"orchard/internal/tasks"
)

const taskKeystore = "keystore"

func (b *ProjectBar) signingProject(next func(id, path string, p coffer.Project)) {
	r := b.env.WS.Repo(b.repoID())
	if r == nil {
		return
	}
	id, path := r.ID, r.Path
	core.Query(b.env.WS, func(ctx context.Context) (coffer.Project, error) {
		return signing.Project(ctx, path)
	}, func(p coffer.Project, err error) {
		if err != nil {
			b.env.Fail("Reading the signing project", err)
			return
		}
		if b.repoID() == id {
			next(id, path, p)
		}
	})
}

func (b *ProjectBar) revealKeystore() {
	b.signingProject(func(_, _ string, p coffer.Project) {
		path, err := signing.KeystorePath(p)
		if err != nil {
			b.env.Fail("Finding the release keystore", err)
			return
		}
		b.env.Reveal(filepath.Dir(path))
	})
}

func (b *ProjectBar) copyKeystorePassword() {
	b.signingProject(func(_, _ string, p coffer.Project) {
		b.signingConfirm.Ask("Copy generated keystore password?",
			"This copies the local Android signing password to the clipboard for backup. Paste it directly into Coffer or another trusted password store.",
			"Copy password", false, func() {
				s := b.env.WS.Coffer()
				core.Query(b.env.WS, func(context.Context) (string, error) { return signing.LocalPassword(s, p) }, func(pass string, err error) {
					if err != nil {
						b.env.Fail("Finding the generated password", err)
						return
					}
					b.env.Copy("Keystore password", pass)
				})
			})
	})
}

func (b *ProjectBar) createKeystore() {
	if !b.env.CanSignWithCoffer() {
		if b.env.OpenCoffer != nil {
			b.env.OpenCoffer()
		}
		return
	}
	b.signingProject(func(id, path string, p coffer.Project) {
		if b.env.Tasks.Running(id, taskKeystore) != nil {
			return
		}
		b.signingConfirm.Ask("Create keystore.release?",
			"Create an Android release key with a Coffer-generated password and save both to the matched app in Coffer. Coffer Secrets will include ANDROID_KEYSTORE_BASE64 and GIODE_KEYSTORE_PASS. An earlier Orchard import can be completed without replacing the key.",
			"Create keystore", false, func() {
				if b.env.Tasks.Running(id, taskKeystore) != nil {
					return
				}
				src := b.env.WS.Coffer()
				b.env.Tasks.StartJob(id, path, taskKeystore, "Create keystore.release", func(ctx context.Context, j *tasks.Job) error {
					return signing.CreateKeystore(ctx, j, src, path, p)
				})
			})
	})
}

func (b *ProjectBar) startSignedBuild() {
	if !b.env.CanSignWithCoffer() {
		if b.env.OpenCoffer != nil {
			b.env.OpenCoffer()
		}
		return
	}
	if b.running(taskBuild) {
		return
	}
	var targets, skipped []string
	for _, target := range b.targets.Targets() {
		if !signing.Supported(target) {
			skipped = append(skipped, target)
			continue
		}
		if runtime.GOOS != "darwin" && (target == "ios" || target == "macos" || target == "dmg") {
			b.env.Toasts.Show(giode.ToastWarning, "Signed iOS and macOS builds need a Mac with Xcode.")
			return
		}
		targets = append(targets, target)
	}
	if len(targets) == 0 {
		b.env.Toasts.Show(giode.ToastInfo, "Choose Android APK, Android App Bundle, iOS, macOS or DMG under Build targets first.")
		return
	}
	b.signingProject(func(id, path string, p coffer.Project) {
		destination := p.Repository
		if destination == "" {
			destination = p.BundleID
		}
		targetList := strings.Join(targets, ", ")
		message := "Build " + targetList + " for " + destination + " from " + path + ". Continue only if you trust this checkout and its build scripts. Coffer must be open and unlocked."
		if len(skipped) > 0 {
			message += " Other selected targets will not run: " + strings.Join(skipped, ", ") + "."
		}
		b.signingConfirm.Ask("Build with Coffer?", message, "Build signed", false, func() {
			if b.env.Tasks.Running(id, taskBuild) != nil {
				return
			}
			src := b.env.WS.Coffer()
			b.env.Tasks.StartJob(id, path, taskBuild, "Build signed "+targetList, func(ctx context.Context, j *tasks.Job) error {
				return signing.Build(ctx, j, src, path, p, targets)
			})
		})
	})
}
