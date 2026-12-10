package signing

import (
	"archive/zip"
	"context"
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
func (f *fakeSource) SaveLocalPassword(_, password string) error { f.password = password; return nil }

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
	if err := os.Mkdir(dir, 0700); err != nil {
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
	if err := os.WriteFile(filepath.Join(dir, "giode.toml"), []byte("[app]\nname='Example'\nid='com.example.app'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	project := coffer.Project{Repository: "github.com/example/app", BundleID: "com.example.app"}
	source := &fakeSource{meta: coffer.Metadata{App: "Example", BundleID: project.BundleID}}
	executor := testExecutor{t, func(bin string, args []string, env map[string]string, show bool, w io.Writer) error {
		for _, a := range args {
			if source.password != "" && strings.Contains(a, source.password) {
				t.Fatal("password was put in argv")
			}
		}
		if show {
			if bin != "giode" || env[keystoreEnv] != "" || env[AndroidPassword] != "" {
				t.Fatal("build got signing secrets")
			}
			return writeTestZIP(args[2])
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
		return cmd.Run()
	}}
	if err := CreateKeystore(t.Context(), executor, source, dir, project); err != nil {
		t.Fatal(err)
	}
	key, err := KeystorePath(project)
	if err != nil || filepath.Dir(key) == dir || filepath.Base(key) != "keystore.release" {
		t.Fatal("unexpected keystore path")
	}
	before, err := os.ReadFile(key)
	if err != nil || len(before) == 0 {
		t.Fatalf("no key: %v", err)
	}
	if err := CreateKeystore(t.Context(), executor, source, dir, project); err == nil {
		t.Fatal("existing key could be overwritten")
	}
	after, _ := os.ReadFile(key)
	if !slices.Equal(before, after) {
		t.Fatal("key was overwritten")
	}
	// Simulate moving the keystore into Coffer: delete the generated file
	// so signing cannot pass by accidentally using the local fallback.
	if err := os.Remove(key); err != nil {
		t.Fatal(err)
	}
	source.meta.Assets = []coffer.AssetSummary{{ID: "vault-jks", Name: "Release", Kind: "file", Filename: "keystore.release"}}
	source.fetch = func(p coffer.Project, names, assets []string) (coffer.Bundle, error) {
		if p != project || len(names) != 0 || !slices.Equal(assets, []string{"vault-jks"}) {
			t.Fatal("not using the matched vault asset")
		}
		return coffer.Bundle{Assets: map[string]coffer.Asset{"vault-jks": {Kind: "file", Data: slices.Clone(before), Password: source.password}}}, nil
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
