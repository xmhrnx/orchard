package signing

import (
	"archive/zip"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"orchard/internal/coffer"
)

type fakeSource struct {
	meta     coffer.Metadata
	password string
	fetch    func(coffer.Project, []string, []string) (coffer.Bundle, error)
}

func (f *fakeSource) Lookup(_ context.Context, _ coffer.Project) (coffer.Metadata, error) {
	return f.meta, nil
}

func (f *fakeSource) Fetch(_ context.Context, p coffer.Project, names, assets []string) (coffer.Bundle, error) {
	if f.fetch == nil {
		return coffer.Bundle{}, errors.New("unexpected secrets fetch")
	}
	return f.fetch(p, names, assets)
}

func (f *fakeSource) LocalPassword(string) (string, error) {
	if f.password == "" {
		return "", errors.New("missing local password")
	}
	return f.password, nil
}

type fixtureKeystoreSource struct {
	fakeSource
	prepare func(coffer.Project) (coffer.KeystorePreparation, error)
	store   func(string, []byte) (string, error)
	add     func(coffer.Project, string) error
}

func (s *fixtureKeystoreSource) AddKeystorePassword(_ context.Context, p coffer.Project, pass string) error {
	return s.add(p, pass)
}

func (s *fixtureKeystoreSource) PrepareKeystore(_ context.Context, p coffer.Project) (coffer.KeystorePreparation, error) {
	return s.prepare(p)
}

func (s *fixtureKeystoreSource) StoreKeystore(_ context.Context, id string, data []byte) (string, error) {
	return s.store(id, data)
}

type testExecutor struct {
	t       *testing.T
	execute func(string, []string, map[string]string, bool, io.Writer) error
}

func (x testExecutor) Log(string) {}
func (x testExecutor) Run(_, bin string, args []string, env map[string]string, show bool, w io.Writer) error {
	return x.execute(bin, args, env, show, w)
}

func TestCreateKeystoreAndSignBundleWithJDK(t *testing.T) {
	if _, err := exec.LookPath(jdk("keytool")); err != nil {
		t.Skip("JDK keytool is not installed")
	}
	jarsigner, err := exec.LookPath(jdk("jarsigner"))
	var jarArgs []string
	if err != nil {
		// This cloud image ships the jartool module but not its launcher.
		jarsigner, err = exec.LookPath(jdk("java"))
		if err != nil {
			t.Skip("JDK jarsigner is unavailable")
		}
		jarArgs = []string{"-m", "jdk.jartool/sun.security.tools.jarsigner.Main"}
		if exec.Command(jarsigner, append(slices.Clone(jarArgs), "-help")...).Run() != nil {
			t.Skip("JDK jarsigner module is unavailable")
		}
	}
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "app")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "settings"))
	t.Setenv("HOME", tmp)
	t.Setenv("APPDATA", filepath.Join(tmp, "settings"))
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/example/app.git"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "giode.toml"), []byte("[app]\nname='Example'\nid='com.example.app'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	project := coffer.Project{Repository: "github.com/example/app", BundleID: "com.example.app"}
	const password = "coffer-generated-fixture"
	const importID = "one-use-preparation"
	const assetID = "vault-jks"
	var prepared, stored, verified int
	var saved []byte
	source := &fixtureKeystoreSource{fakeSource: fakeSource{meta: coffer.Metadata{App: "Example", BundleID: project.BundleID}}}
	source.prepare = func(p coffer.Project) (coffer.KeystorePreparation, error) {
		prepared++
		if p != project {
			t.Fatal("prepared a key for the wrong app")
		}
		return coffer.KeystorePreparation{ImportID: importID, Password: password}, nil
	}
	source.store = func(id string, data []byte) (string, error) {
		stored++
		if id != importID || len(data) == 0 || verified != 1 {
			t.Fatal("stored an unverified keystore")
		}
		saved = slices.Clone(data)
		source.meta.Names = []string{coffer.KeystoreFileMapping, coffer.KeystorePassMapping, AndroidAlias}
		source.meta.Assets = []coffer.AssetSummary{{ID: assetID, Kind: "file", Filename: "keystore.release", Detail: "Android release keystore"}}
		// The write committed, but the transport lost its response.
		return "", coffer.ErrOffline
	}
	var added bool
	source.add = func(p coffer.Project, pass string) error {
		if added || p != project || pass != password || len(saved) == 0 {
			t.Fatal("unexpected password write")
		}
		added = true
		source.meta.Names = append(source.meta.Names, AndroidPassword)
		return nil
	}
	source.fetch = func(p coffer.Project, names, assets []string) (coffer.Bundle, error) {
		if p == project && len(assets) == 0 && len(names) == 1 {
			if names[0] == AndroidFile {
				return coffer.Bundle{Values: map[string]string{AndroidFile: base64.StdEncoding.EncodeToString(saved)}}, nil
			}
			if names[0] == AndroidPassword && added {
				return coffer.Bundle{Values: map[string]string{AndroidPassword: password}}, nil
			}
		}

		if p != project || len(names) != 0 || !slices.Equal(assets, []string{assetID}) || len(saved) == 0 {
			t.Fatal("did not use the imported asset and its own password")
		}
		return coffer.Bundle{Assets: map[string]coffer.Asset{assetID: {Kind: "file", Data: slices.Clone(saved), Password: password}}}, nil
	}
	executor := testExecutor{t, func(bin string, args []string, env map[string]string, show bool, w io.Writer) error {
		for _, a := range args {
			if strings.Contains(a, password) {
				t.Fatal("password was put in argv")
			}
		}
		if show {
			if bin != "giode" || env[keystoreEnv] != "" || env[AndroidPassword] != "" {
				t.Fatal("build got signing secrets")
			}
			return writeTestZIP(args[2])
		}
		if bin == jdk("keytool") && (slices.Contains(args, "-genkeypair") || slices.Contains(args, "-list")) && env[keystoreEnv] != password {
			t.Fatal("keytool did not use Coffer's password")
		}
		if bin == jdk("jarsigner") {
			bin = jarsigner
			args = append(slices.Clone(jarArgs), args...)
		}
		cmd := exec.CommandContext(t.Context(), bin, args...)
		cmd.Env = os.Environ()
		for k, v := range env {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
		if len(jarArgs) > 0 && slices.Contains(args, "-verify") {
			// -J is launcher-only. Set JVM system properties in the wrapper.
			filtered := []string{"-Duser.language=en", "-Duser.country=US"}
			for _, a := range args {
				if !strings.HasPrefix(a, "-J") {
					filtered = append(filtered, a)
				}
			}
			cmd.Args = append([]string{bin}, filtered...)
		}
		cmd.Stdout = w
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		if err == nil && bin == jdk("keytool") && slices.Contains(args, "-list") {
			verified++
		}
		return err
	}}
	if err := CreateKeystore(t.Context(), executor, source, dir, project); err != nil {
		t.Fatal(err)
	}
	if !added || prepared != 1 || stored != 1 {
		t.Fatal("the lost receipt must not cause another write")
	}
	key, err := KeystorePath(project)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(key); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the new key was retained locally")
	}
	if err := CreateKeystore(t.Context(), executor, source, dir, project); err == nil || prepared != 1 || stored != 1 {
		t.Fatal("an existing Coffer key could be replaced")
	}
	// A key imported before Orchard wrote the Giode password mapping
	// must be repairable without running keytool or importing a new file.
	added = false
	source.meta.Names = slices.DeleteFunc(source.meta.Names, func(n string) bool { return n == AndroidPassword })
	if err := CreateKeystore(t.Context(), executor, source, dir, project); err != nil {
		t.Fatal(err)
	}
	if !added || prepared != 1 || stored != 1 || verified != 1 {
		t.Fatal("repair did not reuse the original Coffer keystore")
	}
	if err := Build(t.Context(), executor, source, dir, project, []string{"aab"}); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "dist", "signed", "*", "Example.aab"))
	if err != nil || len(files) != 1 {
		t.Fatalf("signed product not published: %v %v", files, err)
	}
	reader, err := zip.OpenReader(files[0])
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	names := map[string]bool{}
	for _, f := range reader.File {
		names[f.Name] = true
	}
	if names["META-INF/DEBUG.RSA"] || !names["META-INF/RELEASE.RSA"] || !names["base/manifest/AndroidManifest.xml"] || !names["META-INF/other"] {
		t.Fatalf("incorrect signatures or bundle entries: %v", names)
	}
}

func writeTestZIP(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := zip.NewWriter(f)
	for _, name := range []string{"base/manifest/AndroidManifest.xml", "META-INF/DEBUG.RSA", "META-INF/DEBUG.SF", "META-INF/MANIFEST.MF", "META-INF/other"} {
		entry, err := w.Create(name)
		if err != nil {
			f.Close()
			return err
		}
		_, _ = io.WriteString(entry, "test")
	}
	return errors.Join(w.Close(), f.Close())
}

func TestAppleSigningDecisions(t *testing.T) {
	if err := acceptedNotarization(strings.NewReader(`{"status":"Invalid"}`)); err == nil {
		t.Fatal("accepted failed notarization")
	}
	if err := acceptedNotarization(strings.NewReader(`{"status":"Accepted"}`)); err != nil {
		t.Fatal(err)
	}
}

func TestProfilesSelectBothBundlesWithoutMappings(t *testing.T) {
	meta := coffer.Metadata{Assets: []coffer.AssetSummary{
		{ID: "wrong", Kind: "profile", Filename: "mac.provisionprofile", Platforms: []string{"OSX"}},
		{ID: "app", Kind: "profile", Detail: "App Store · com.example.app", Platforms: []string{"iOS"}},
		{ID: "share", Kind: "profile", Detail: "App Store · com.example.app.share", Platforms: []string{"iOS"}},
	}}
	a, err := profileInput(meta, "com.example.app", false)
	if err != nil || a.asset.ID != "app" {
		t.Fatal("app profile was not discovered", err)
	}
	b, err := profileInput(meta, "com.example.app.share", true)
	if err != nil || b.asset.ID != "share" {
		t.Fatal("extension profile was not discovered", err)
	}
	meta.Assets = append(meta.Assets, coffer.AssetSummary{ID: "other", Kind: "profile", Detail: "Ad Hoc · com.example.app", Platforms: []string{"iOS"}})
	if _, err := profileInput(meta, "com.example.app", false); err == nil {
		t.Fatal("guessed between app profiles")
	}
}

func TestDiscoverNeverOverridesConflictingGitLink(t *testing.T) {
	s := &fakeSource{meta: coffer.Metadata{App: "Wrong", BundleID: "com.other.app"}}
	if _, _, err := discover(t.Context(), s, coffer.Project{Repository: "github.com/example/app", BundleID: "com.example.app"}); err == nil {
		t.Fatal("accepted conflicting Git link")
	}
}
