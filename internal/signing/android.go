package signing

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"orchard/internal/coffer"
)

const keystoreEnv = "ORCHARD_ANDROID_STORE_PASSWORD"
const keyPassEnv = "ORCHARD_ANDROID_KEY_PASSWORD"

func jdk(name string) string {
	if dir := os.Getenv("JAVA_HOME"); dir != "" && filepath.IsAbs(dir) {
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		return filepath.Join(dir, "bin", name)
	}
	return name
}

// Coffer tags keystores imported by the prepare/store endpoint. Use the
// asset's own password so old unrelated alias and password mappings cannot
// override credentials for a newly generated release key.
func importedAndroidKey(a coffer.AssetSummary) bool {
	return !a.Shared && a.Kind == "file" && a.Filename == "keystore.release" && a.Detail == "Android release keystore"
}

func androidKey(m coffer.Metadata) (item, error) {
	created, err := pick(m, "imported Android keystores", importedAndroidKey)
	if err != nil || created.ID != "" {
		return item{asset: created}, err
	}
	if n := mapping(m, AndroidFile); n != "" {
		return item{name: n}, nil
	}
	a, err := pick(m, "Android keystores", func(a coffer.AssetSummary) bool {
		if a.Kind != "file" {
			return false
		}
		file := strings.ToLower(a.Filename)
		ext := filepath.Ext(file)
		return ext == ".jks" || ext == ".keystore" || file == "keystore.release" ||
			((ext == ".p12" || ext == ".pfx" || ext == ".pkcs12") && strings.Contains(description(a), "android"))
	})
	return item{asset: a}, err
}

type keystoreSource interface {
	Source
	PrepareKeystore(context.Context, coffer.Project) (coffer.KeystorePreparation, error)
	StoreKeystore(context.Context, string, []byte) (string, error)
}

func CreateKeystore(ctx context.Context, x Executor, src keystoreSource, dir string, project coffer.Project) error {
	if err := recheck(ctx, dir, project); err != nil {
		return err
	}
	dest, err := KeystorePath(project)
	if err != nil {
		return err
	}
	if err := outsideRepo(dir, filepath.Dir(dest)); err != nil {
		return err
	}
	if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		return errors.New("the local keystore.release already exists or cannot be accessed; it was not replaced")
	}
	if project.Repository != "" {
		old, err := storedKeystore(project.Repository)
		if err != nil {
			return err
		}
		if _, err := os.Lstat(old); !errors.Is(err, os.ErrNotExist) {
			return errors.New("a release keystore from the previous Orchard version already exists for this remote; import that key into Coffer instead of replacing it")
		}
	}
	c, err := config(dir)
	if err != nil {
		return err
	}
	selected, m, err := discover(ctx, src, project)
	if err != nil {
		return err
	}
	input, err := androidKey(m)
	if err != nil {
		return err
	}
	if input.name != "" || input.asset.ID != "" {
		return errors.New("Coffer already supplies a release keystore for this project; use that key instead")
	}
	prepared, err := src.PrepareKeystore(ctx, selected)
	if err != nil {
		return err
	}
	pass := prepared.Password
	tmp, err := privateStage(dir, "orchard-keystore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	staged := filepath.Join(tmp, "keystore.release")
	args := []string{"-genkeypair", "-storetype", "PKCS12", "-keystore", staged,
		"-alias", "release", "-keyalg", "RSA", "-keysize", "2048", "-validity", "10950",
		"-storepass:env", keystoreEnv, "-keypass:env", keystoreEnv,
		"-dname", "CN=" + artifactName(c.App.Name)}
	if err := x.Run("Generating keystore.release", jdk("keytool"), args, map[string]string{keystoreEnv: pass}, false, nil); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := x.Run("Verifying generated keystore with Coffer's password", jdk("keytool"),
		[]string{"-list", "-alias", "release", "-keystore", staged, "-storepass:env", keystoreEnv},
		map[string]string{keystoreEnv: pass}, false, nil); err != nil {
		return err
	}
	if err := recheck(ctx, dir, project); err != nil {
		return err
	}
	f, err := os.Open(staged)
	if err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(f, coffer.MaxKeystoreBytes+1))
	defer clear(data)
	closeErr := f.Close()
	if err := errors.Join(err, closeErr); err != nil {
		return err
	}
	if len(data) == 0 || len(data) > coffer.MaxKeystoreBytes {
		return errors.New("generated keystore does not meet Coffer's file size limit")
	}
	x.Log("Saving keystore and password in Coffer")
	if _, err := src.StoreKeystore(ctx, prepared.ImportID, data); err != nil {
		// A lost receipt does not tell us whether Coffer committed the write.
		// Never prepare another key automatically. Read back the exact file
		// and password before reporting success.
		if errors.Is(err, coffer.ErrImportConflict) || errors.Is(err, coffer.ErrImportExpired) ||
			errors.Is(err, coffer.ErrWriteDenied) || errors.Is(err, coffer.ErrWriteUnsupported) || ctx.Err() != nil {
			return err
		}
		if !keystoreStored(ctx, src, selected, data, pass) {
			return fmt.Errorf("Coffer keystore save could not be confirmed; check the app in Coffer before retrying: %w", err)
		}
	}
	x.Log("Saved keystore.release to the matched app in Coffer. Signed Android builds will use it.")
	return nil
}

func keystoreStored(ctx context.Context, src Source, project coffer.Project, data []byte, password string) bool {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	m, err := src.Lookup(ctx, project)
	if err != nil {
		return false
	}
	a, err := pick(m, "imported Android keystores", importedAndroidKey)
	if err != nil || a.ID == "" {
		return false
	}
	b, err := src.Fetch(ctx, project, nil, []string{a.ID})
	if err != nil {
		return false
	}
	defer b.Clear()
	saved := b.Assets[a.ID]
	return saved.Kind == "file" && bytes.Equal(saved.Data, data) && saved.Password == password
}

var aliasPattern = regexp.MustCompile(`^[A-Za-z0-9_.][A-Za-z0-9_.-]{0,127}$`)

func androidAlias(x Executor, key, configured string, env map[string]string) (string, error) {
	if configured == "" {
		var report bytes.Buffer
		args := []string{"-J-Duser.language=en", "-J-Duser.country=US", "-list", "-v", "-keystore", key, "-storepass:env", keystoreEnv}
		if err := x.Run("Reading signing key alias", jdk("keytool"), args, env, false, &report); err != nil {
			return "", err
		}
		var aliases []string
		var alias string
		for line := range strings.SplitSeq(report.String(), "\n") {
			line = strings.TrimSpace(line)
			if n, ok := strings.CutPrefix(line, "Alias name: "); ok {
				alias = n
			}
			if line == "Entry type: PrivateKeyEntry" && alias != "" {
				aliases = append(aliases, alias)
				alias = ""
			}
		}
		if len(aliases) != 1 {
			return "", errors.New("the Android keystore does not have exactly one signing key; set its ANDROID_KEY_ALIAS in Coffer")
		}
		configured = aliases[0]
	}
	if !aliasPattern.MatchString(configured) {
		return "", errors.New("invalid Android signing key alias")
	}
	return configured, nil
}

func buildAndroid(ctx context.Context, x Executor, src Source, project, selected coffer.Project, m coffer.Metadata, tmp, target, out string) error {
	input, err := androidKey(m)
	if err != nil {
		return err
	}
	var jar string
	if target == "android" {
		jar, err = apkSigner()
		if err != nil {
			return err
		}
	}
	draft := filepath.Join(tmp, "build"+targetExt(target))
	if err := build(x, target, draft, false, nil); err != nil {
		return err
	}
	var key, pass, keyPass, alias string
	if input.name != "" || input.asset.ID != "" {
		var names, assets []string
		input.add(&names, &assets)
		var pw, kpw, an string
		if !importedAndroidKey(input.asset) {
			pw = mapping(m, coffer.KeystorePassMapping, AndroidPassword, "KEYSTORE_PASSWORD")
			kpw = mapping(m, "ANDROID_KEY_PASSWORD")
			an = mapping(m, AndroidAlias)
		}
		for _, n := range []string{pw, kpw, an} {
			if n != "" {
				names = append(names, n)
			}
		}
		b, err := src.Fetch(ctx, selected, names, assets)
		if err != nil {
			return err
		}
		defer b.Clear()
		raw, err := input.data(b)
		if err != nil {
			return err
		}
		defer clear(raw)
		key, err = stageData(tmp, "android-"+target+".keystore", raw)
		if err != nil {
			return err
		}
		defer os.Remove(key)
		pass = b.Assets[input.asset.ID].Password
		if pass == "" {
			pass = b.Values[pw]
		}
		keyPass, alias = b.Values[kpw], b.Values[an]
		x.Log("Using Android release keystore from Coffer")
	} else {
		key, err = KeystorePath(project)
		if err != nil {
			return err
		}
		if info, err := os.Lstat(key); err != nil || !info.Mode().IsRegular() {
			return errors.New("no Android release keystore found in Coffer or generated locally")
		}
		pass, err = src.LocalPassword(projectKey(project))
		if err != nil {
			return err
		}
		alias = "release"
		x.Log("Using Orchard-generated Android release keystore")
	}
	if keyPass == "" {
		keyPass = pass
	}
	if pass == "" || strings.ContainsRune(pass, 0) || strings.ContainsRune(keyPass, 0) {
		return errors.New("the Android keystore has no usable password in Coffer or the system credential store")
	}
	env := map[string]string{keystoreEnv: pass, keyPassEnv: keyPass}
	alias, err = androidAlias(x, key, alias, env)
	if err != nil {
		return err
	}
	if target == "android" {
		if err := x.Run("Signing Android APK", jdk("java"), []string{"-jar", jar, "sign", "--ks", key, "--ks-key-alias", alias,
			"--ks-pass", "env:" + keystoreEnv, "--key-pass", "env:" + keyPassEnv, "--out", out, draft}, env, false, nil); err != nil {
			return err
		}
		return x.Run("Verifying Android APK", jdk("java"), []string{"-jar", jar, "verify", out}, nil, false, nil)
	}
	unsigned := filepath.Join(tmp, "unsigned.aab")
	if err := removeJarSignatures(draft, unsigned); err != nil {
		return err
	}
	if err := x.Run("Signing Android App Bundle", jdk("jarsigner"), []string{"-keystore", key, "-storepass:env", keystoreEnv,
		"-keypass:env", keyPassEnv, "-signedjar", out, unsigned, alias}, env, false, nil); err != nil {
		return err
	}
	var report bytes.Buffer
	if err := x.Run("Verifying Android App Bundle", jdk("jarsigner"), []string{"-J-Duser.language=en", "-J-Duser.country=US", "-verify", out}, nil, false, &report); err != nil {
		return err
	}
	if !strings.Contains(report.String(), "jar verified.") {
		return errors.New("Android bundle signature could not be verified")
	}
	return nil
}

func removeJarSignatures(src, dst string) (err error) {
	in, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer in.Close()
	file, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	out := zip.NewWriter(file)
	defer func() { err = errors.Join(err, out.Close()) }()
	for _, member := range in.File {
		if jarSignature(member.Name) {
			continue
		}
		// Copy compressed members unchanged without extracting to disk.
		if err := out.Copy(member); err != nil {
			return err
		}
	}
	return nil
}

func jarSignature(name string) bool {
	entry, ok := strings.CutPrefix(strings.ToUpper(name), "META-INF/")
	if !ok || strings.ContainsRune(entry, '/') {
		return false
	}
	return entry == "MANIFEST.MF" || strings.HasPrefix(entry, "SIG-") || slices.Contains([]string{".SF", ".RSA", ".DSA", ".EC"}, filepath.Ext(entry))
}

func apkSigner() (string, error) {
	home, _ := os.UserHomeDir()
	for _, root := range []string{os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT"),
		filepath.Join(home, "Library", "Android", "sdk"), filepath.Join(home, "Android", "Sdk"),
		filepath.Join(home, ".android", "sdk"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Android", "Sdk")} {
		if !filepath.IsAbs(root) {
			continue
		}
		entries, _ := os.ReadDir(filepath.Join(root, "build-tools"))
		slices.SortFunc(entries, func(a, b os.DirEntry) int {
			return slices.Compare(sdkVersion(b.Name()), sdkVersion(a.Name()))
		})
		for _, entry := range entries {
			if !entry.IsDir() || len(sdkVersion(entry.Name())) == 0 {
				continue
			}
			path := filepath.Join(root, "build-tools", entry.Name(), "lib", "apksigner.jar")
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
				return path, nil
			}
		}
	}
	return "", errors.New("Android build-tools apksigner.jar was not found; run Giode's Android setup")
}

func sdkVersion(name string) []int {
	var numbers []int
	base, _, _ := strings.Cut(name, "-")
	for _, s := range strings.Split(base, ".") {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			return nil
		}
		numbers = append(numbers, n)
	}
	if base == name {
		numbers = append(numbers, 1)
	} else {
		numbers = append(numbers, 0)
	}
	return numbers
}
