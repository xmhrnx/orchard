// Package signing builds release artifacts without passing Coffer passwords or
// private keys to repository build scripts, task history, or process arguments.
package signing

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"orchard/internal/coffer"
)

const (
	AndroidPassword = "GIODE_KEYSTORE_PASS"
	AndroidFile     = "ANDROID_KEYSTORE_BASE64"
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

type Source interface {
	Lookup(context.Context, coffer.Project) (coffer.Metadata, error)
	Fetch(context.Context, coffer.Project, []string, []string) (coffer.Bundle, error)
	LocalPassword(string) (string, error)
	SaveLocalPassword(string, string) error
}

type buildConfig struct {
	App struct {
		Name        string
		ID          string
		ShareTarget bool `toml:"share_target"`
	}
	MacOS struct {
		NotaryID string `toml:"notary_id"`
	}
}

func config(dir string) (buildConfig, error) {
	var c buildConfig
	_, err := toml.DecodeFile(filepath.Join(dir, "giode.toml"), &c)
	if err != nil {
		return c, errors.New("could not read giode.toml")
	}
	return c, nil
}

func targetExt(target string) string {
	switch target {
	case "android":
		return ".apk"
	case "aab":
		return ".aab"
	case "ios":
		return ".ipa"
	case "macos":
		return ".app"
	case "dmg":
		return ".dmg"
	}
	return ""
}

func Supported(target string) bool { return targetExt(target) != "" }

func apple(target string) bool { return target == "ios" || target == "macos" || target == "dmg" }

var unsafeName = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func artifactName(name string) string {
	name = strings.Trim(unsafeName.ReplaceAllString(strings.TrimSpace(name), "-"), ".-")
	if len(name) > 80 {
		name = name[:80]
	}
	if name == "" {
		return "Orchard-build"
	}
	// Prefix Windows reserved file names, even when running on Unix and
	// building for a user who will share an artifact.
	base, _, _ := strings.Cut(strings.ToUpper(name), ".")
	if slices.Contains([]string{"CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9"}, base) {
		name = "app-" + name
	}
	return name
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
	if err := os.Mkdir(artifacts, 0700); err != nil {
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
	for k, v := range overrides {
		env[k] = v
	}
	return env
}

func build(x Executor, target, path string, release bool, env map[string]string) error {
	args := []string{"build", "-o", path}
	if release {
		args = append(args, "-release")
	}
	return x.Run("Building "+target, "giode", append(args, target), signingEnv(env), true, nil)
}

func decodeMapping(value string) ([]byte, error) {
	raw, err := base64.StdEncoding.Strict().DecodeString(value)
	if err != nil || len(raw) == 0 {
		clear(raw)
		return nil, errors.New("Coffer returned a missing or invalid base64 signing file")
	}
	return raw, nil
}

func stageData(dir, name string, raw []byte) (string, error) {
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, raw, 0600); err != nil {
		return "", err
	}
	return path, nil
}

func privateStage(repo, prefix string) (string, error) {
	staged, err := os.MkdirTemp("", prefix)
	if err != nil {
		return "", err
	}
	if err := outsideRepo(repo, staged); err != nil {
		_ = os.Remove(staged)
		return "", err
	}
	return staged, nil
}

// Resolve existing parents so a TMPDIR or config symlink cannot put a
// signing file in the checkout.
func outsideRepo(repo, candidate string) error {
	root, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return err
	}
	for {
		resolved, err := filepath.EvalSymlinks(candidate)
		if err == nil {
			relative, err := filepath.Rel(root, resolved)
			if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
				return errors.New("the temporary or config directory points into the Git checkout")
			}
			return nil
		}
		parent := filepath.Dir(candidate)
		if !errors.Is(err, os.ErrNotExist) || parent == candidate {
			return err
		}
		candidate = parent
	}
}

func copyExclusive(src, dst string, mode os.FileMode) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, out.Close())
		if err != nil {
			_ = os.Remove(dst)
		}
	}()
	_, err = io.Copy(out, in)
	return err
}

func publish(ctx context.Context, x Executor, dir, artifacts string) error {
	parent := filepath.Join(dir, "dist", "signed")
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".staging-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	entries, err := os.ReadDir(artifacts)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		from, to := filepath.Join(artifacts, e.Name()), filepath.Join(stage, e.Name())
		if e.IsDir() {
			// ditto preserves macOS bundle symlinks and metadata.
			if err := x.Run("Staging signed app", "/usr/bin/ditto", []string{from, to}, nil, false, nil); err != nil {
				return err
			}
		} else {
			if err := copyExclusive(from, to, 0644); err != nil {
				return err
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	out := filepath.Join(parent, time.Now().Format("20060102-150405")+"-"+strings.TrimPrefix(filepath.Base(stage), ".staging-"))
	if err := os.Rename(stage, out); err != nil {
		return err
	}
	x.Log("Signed artifacts: " + out)
	return nil
}

// KeystorePath is deterministic by canonical remote, outside every checkout.
// An existing Coffer file grant takes precedence over this generated key.
func KeystorePath(project coffer.Project) (string, error) {
	return storedKeystore(projectKey(project))
}

func storedKeystore(key string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Orchard", "signing", fmt.Sprintf("%x", sha256.Sum256([]byte(key))), "keystore.release"), nil
}
