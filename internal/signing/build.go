// Package signing builds release artifacts without passing Coffer passwords or
// private keys to repository build scripts, task history, or process arguments.
package signing

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"

	"orchard/internal/coffer"
)

// Names of the build inputs Orchard asks Coffer for.
const (
	AndroidPassword = coffer.GiodeKeystorePass
	AndroidFile     = coffer.KeystoreFileMapping
	AndroidAlias    = "ANDROID_KEY_ALIAS"
	IOSProfile      = "BUILD_PROVISION_PROFILE_BASE64"
	IOSShare        = "IOS_SHARE_PROFILE_BASE64"
	MacIdentity     = "GIODE_MACOS_IDENTITY"
	NotaryKey       = "APP_STORE_CONNECT_API_KEY_BASE64"
	NotaryKeyID     = "APP_STORE_CONNECT_API_KEY_ID"
	NotaryIssuer    = "APP_STORE_CONNECT_ISSUER_ID"
)

// Executor keeps secret-bearing commands and ordinary build output separate.
type Executor interface {
	Log(string)
	Run(label, bin string, args []string, env map[string]string, show bool, output io.Writer) error
}

// Source supplies the signing inputs of a build.
type Source interface {
	Lookup(context.Context, coffer.Project) (coffer.Metadata, error)
	Fetch(context.Context, coffer.Project, []string, []string) (coffer.Bundle, error)
	LocalPassword(string) (string, error)
}

// Build validates every target before requesting anything and stages finished
// artifacts separately from signing files. A failed job publishes no outputs.
func Build(ctx context.Context, x Executor, src Source, dir string, project coffer.Project, targets []string) error {
	c, err := config(dir)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return errors.New("select at least one signing target")
	}
	seen := map[string]bool{}
	androidOnly := true
	for _, target := range targets {
		if !Supported(target) || seen[target] {
			return errors.New("invalid signed build targets")
		}
		seen[target] = true
		androidOnly = androidOnly && !apple(target)
		if apple(target) && runtime.GOOS != "darwin" {
			return errors.New("signed iOS and macOS builds need a Mac with Xcode")
		}
		if (target == "macos" || target == "dmg") && c.MacOS.NotaryID != "" {
			return errors.New("remove the legacy macos.notary_id setting before a Coffer build; Orchard reads the notarization credentials from Coffer instead")
		}
	}
	if err := recheck(ctx, dir, project); err != nil {
		return err
	}
	selected, metadata, err := discover(ctx, src, project)
	if err != nil {
		if !androidOnly || !errors.Is(err, coffer.ErrNoApp) {
			return err
		}
		// A new Android app can use a key explicitly generated in Orchard,
		// without first creating a placeholder entry in Coffer.
		key, pathErr := KeystorePath(project)
		if pathErr != nil {
			return pathErr
		}
		if info, statErr := os.Lstat(key); statErr != nil || !info.Mode().IsRegular() {
			return err
		}
		metadata = coffer.Metadata{}
		x.Log("No matching Coffer app; using the explicitly generated local Android key")
	} else {
		x.Log("Coffer matched the project's signing app")
	}
	tmp, err := privateStage(dir, "orchard-sign-")
	if err != nil {
		return fmt.Errorf("create private signing directory: %w", err)
	}
	defer os.RemoveAll(tmp)
	artifacts := filepath.Join(tmp, "artifacts")
	if err := os.Mkdir(artifacts, 0o700); err != nil {
		return err
	}
	base := artifactName(c.App.Name)
	for _, target := range targets {
		if err := recheck(ctx, dir, project); err != nil {
			return err
		}
		out := filepath.Join(artifacts, base+targetExt(target))
		switch target {
		case "android", "aab":
			err = buildAndroid(ctx, x, src, project, selected, metadata, tmp, target, out)
		case "ios":
			err = buildIOS(ctx, x, src, selected, metadata, tmp, out, c.App.ID, c.App.ShareTarget)
		case "macos", "dmg":
			err = buildMac(ctx, x, src, selected, metadata, tmp, target, out)
		}
		if err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return publish(ctx, x, dir, artifacts)
}

func signingEnv(overrides map[string]string) map[string]string {
	env := map[string]string{
		"GIODE_NOTARY_ID": "", "GIODE_NOTARY_TEAM_ID": "", "GIODE_NOTARY_PASS": "",
		"GIODE_MACOS_IDENTITY": "", "GIODE_IOS_PROFILE": "", "GIODE_IOS_SHARE_PROFILE": "",
		AndroidPassword: "", AndroidAlias: "", AndroidFile: "", keystoreEnv: "",
		NotaryKey: "", NotaryKeyID: "", NotaryIssuer: "", IOSProfile: "", IOSShare: "",
	}
	maps.Copy(env, overrides)
	return env
}

func build(x Executor, target, path string, release bool, env map[string]string) error {
	args := []string{"build", "-o", path}
	if release {
		args = append(args, "-release")
	}
	return x.Run("Building "+target, "giode", append(args, target), signingEnv(env), true, nil)
}
