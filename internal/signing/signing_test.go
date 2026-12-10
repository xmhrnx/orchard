package signing

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type fakeSource struct {
	t                  *testing.T
	required, optional []string
	values             map[string]string
}

func (f fakeSource) Values(_ context.Context, repository string, required, optional []string) (map[string]string, error) {
	f.t.Helper()
	if repository != "github.com/example/app" || !slices.Equal(f.required, required) || !slices.Equal(f.optional, optional) {
		f.t.Fatalf("wrong signing grant: %q %v %v", repository, required, optional)
	}
	return f.values, nil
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
	if err := os.WriteFile(filepath.Join(dir, "giode.toml"), []byte("[app]\nname='Example'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	const repo = "github.com/example/app"
	const pass = "fixture-password"
	source := fakeSource{t, []string{AndroidPassword}, []string{AndroidFile, AndroidAlias}, map[string]string{AndroidPassword: pass}}
	executor := testExecutor{t, func(bin string, args []string, env map[string]string, show bool, w io.Writer) error {
		for _, a := range args {
			if strings.Contains(a, pass) {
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
	if err := CreateKeystore(t.Context(), executor, source, dir, repo); err != nil {
		t.Fatal(err)
	}
	key, err := KeystorePath(repo)
	if err != nil || filepath.Dir(key) == dir || filepath.Base(key) != "keystore.release" {
		t.Fatal("unexpected keystore path")
	}
	before, err := os.ReadFile(key)
	if err != nil || len(before) == 0 {
		t.Fatalf("no key: %v", err)
	}
	if err := CreateKeystore(t.Context(), executor, source, dir, repo); err == nil {
		t.Fatal("existing key could be overwritten")
	}
	after, _ := os.ReadFile(key)
	if !slices.Equal(before, after) {
		t.Fatal("key was overwritten")
	}
	if err := Build(t.Context(), executor, source, dir, repo, []string{"aab"}); err != nil {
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
	const id1 = "1234567890ABCDEF1234567890ABCDEF12345678"
	const id2 = "A234567890ABCDEF1234567890ABCDEF12345678"
	rows := fmt.Sprintf(" 1) %s \"Developer ID Application: Example (TEAM1)\"\n 2) %s \"Developer ID Application: Other (TEAM2)\"\n", id1, id2)
	if _, err := developerIdentity(rows, ""); err == nil {
		t.Fatal("guessed between identities")
	}
	if got, err := developerIdentity(rows, "Developer ID Application: Example (TEAM1)"); err != nil || got != id1 {
		t.Fatal(got, err)
	}
	if _, err := developerIdentity(strings.ReplaceAll(rows, "Developer ID Application", "Apple Development"), id1); err == nil {
		t.Fatal("accepted development certificate for Developer ID")
	}
	if err := acceptedNotarization(strings.NewReader(`{"status":"Invalid"}`)); err == nil {
		t.Fatal("accepted failed notarization")
	}
	if err := acceptedNotarization(strings.NewReader(`{"status":"Accepted"}`)); err != nil {
		t.Fatal(err)
	}
}

func TestIOSAsksForShareProfileOnlyWhenRequired(t *testing.T) {
	for _, share := range []bool{false, true} {
		approved := []string{IOSProfile}
		values := map[string]string{IOSProfile: "YQ=="}
		if share {
			approved = append(approved, IOSShare)
			values[IOSShare] = "Yg=="
		}
		tmp := t.TempDir()
		x := testExecutor{t, func(bin string, args []string, env map[string]string, _ bool, _ io.Writer) error {
			raw, err := os.ReadFile(env["GIODE_IOS_PROFILE"])
			if bin != "giode" || !slices.Contains(args, "ios") || err != nil || string(raw) != "a" {
				t.Fatal("incorrect main profile")
			}
			if share != (env["GIODE_IOS_SHARE_PROFILE"] != "") {
				t.Fatal("incorrect share profile selection")
			}
			if share {
				raw, err = os.ReadFile(env["GIODE_IOS_SHARE_PROFILE"])
				if err != nil || string(raw) != "b" {
					t.Fatal("missing share profile")
				}
			}
			return errors.New("simulated CLI failure")
		}}
		s := fakeSource{t, approved, nil, values}
		if err := buildIOS(t.Context(), x, s, "github.com/example/app", tmp, filepath.Join(tmp, "App.ipa"), share); err == nil {
			t.Fatal("lost build error")
		}
		if files, _ := os.ReadDir(tmp); len(files) != 0 {
			t.Fatal("profile files remained after failure")
		}
	}
}
