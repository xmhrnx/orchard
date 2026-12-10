package signing

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

const keystoreEnv = "ORCHARD_ANDROID_STORE_PASSWORD"

func jdk(name string) string {
	if dir := os.Getenv("JAVA_HOME"); dir != "" && filepath.IsAbs(dir) {
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		return filepath.Join(dir, "bin", name)
	}
	return name
}

// CreateKeystore generates a key with the approved Coffer password, never
// overwrites a key, and leaves only the protected output outside the checkout.
func CreateKeystore(ctx context.Context, x Executor, src Source, dir, repo string) error {
	if err := checkRemote(ctx, dir, repo); err != nil {
		return err
	}
	dest, err := KeystorePath(repo)
	if err != nil {
		return err
	}
	if err := outsideRepo(dir, filepath.Dir(dest)); err != nil {
		return err
	}
	if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		return errors.New("the local keystore.release already exists or cannot be accessed; it was not replaced")
	}
	c, err := config(dir)
	if err != nil {
		return err
	}
	v, err := src.Values(ctx, repo, []string{AndroidPassword}, []string{AndroidFile, AndroidAlias})
	if err != nil {
		return err
	}
	if _, ok := v[AndroidFile]; ok {
		return errors.New("Coffer already supplies a release keystore for this repository; use that key instead")
	}
	pass := v[AndroidPassword]
	if len(pass) < 6 || strings.ContainsRune(pass, 0) {
		return errors.New("the Coffer keystore password must be at least six characters")
	}
	alias, err := keyAlias(v)
	if err != nil {
		return err
	}
	tmp, err := privateStage(dir, "orchard-keystore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	staged := filepath.Join(tmp, "keystore.release")
	args := []string{"-genkeypair", "-storetype", "PKCS12", "-keystore", staged,
		"-alias", alias, "-keyalg", "RSA", "-keysize", "2048", "-validity", "10950",
		"-storepass:env", keystoreEnv, "-keypass:env", keystoreEnv,
		"-dname", "CN=" + artifactName(c.App.Name)}
	if err := x.Run("Generating keystore.release", jdk("keytool"), args, map[string]string{keystoreEnv: pass}, false, nil); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		return err
	}
	if err := copyExclusive(staged, dest, 0600); err != nil {
		return err
	}
	x.Log("Created " + dest + " — back it up in Coffer before distributing this app.")
	return nil
}

var aliasPattern = regexp.MustCompile(`^[A-Za-z0-9_.][A-Za-z0-9_.-]{0,127}$`)

func keyAlias(values map[string]string) (string, error) {
	alias, provided := values[AndroidAlias]
	if !provided {
		return "release", nil
	}
	if !aliasPattern.MatchString(alias) {
		return "", errors.New("invalid ANDROID_KEY_ALIAS in Coffer")
	}
	return alias, nil
}

func buildAndroid(ctx context.Context, x Executor, src Source, repo, tmp, target, out string) error {
	// The CLI currently passes release signing passwords as arguments. Use
	// its disposable debug output, replace the signature, then verify it.
	var jar string
	if target == "android" {
		var err error
		jar, err = apkSigner()
		if err != nil {
			return err
		}
	}
	draft := filepath.Join(tmp, "build"+targetExt(target))
	if err := build(x, target, draft, false, nil); err != nil {
		return err
	}
	v, err := src.Values(ctx, repo, []string{AndroidPassword}, []string{AndroidFile, AndroidAlias})
	if err != nil {
		return err
	}
	pass := v[AndroidPassword]
	if pass == "" || strings.ContainsRune(pass, 0) {
		return errors.New("Coffer returned an invalid keystore password")
	}
	alias, err := keyAlias(v)
	if err != nil {
		return err
	}
	var key string
	if raw, ok := v[AndroidFile]; ok {
		key, err = writeMapping(tmp, "android-"+target+".keystore", AndroidFile, raw)
		if err != nil {
			return err
		}
		defer os.Remove(key)
	} else {
		key, err = KeystorePath(repo)
		if err != nil {
			return err
		}
		if info, err := os.Lstat(key); err != nil || !info.Mode().IsRegular() {
			return errors.New("no keystore.release found; generate it in Orchard or approve ANDROID_KEYSTORE_BASE64 in Coffer")
		}
	}
	env := map[string]string{keystoreEnv: pass}
	if target == "android" {
		if err := x.Run("Signing Android APK", jdk("java"), []string{"-jar", jar, "sign", "--ks", key, "--ks-key-alias", alias,
			"--ks-pass", "env:" + keystoreEnv, "--key-pass", "env:" + keystoreEnv, "--out", out, draft}, env, false, nil); err != nil {
			return err
		}
		return x.Run("Verifying Android APK", jdk("java"), []string{"-jar", jar, "verify", out}, nil, false, nil)
	}
	unsigned := filepath.Join(tmp, "unsigned.aab")
	if err := removeJarSignatures(draft, unsigned); err != nil {
		return err
	}
	if err := x.Run("Signing Android App Bundle", jdk("jarsigner"), []string{"-keystore", key, "-storepass:env", keystoreEnv,
		"-keypass:env", keystoreEnv, "-signedjar", out, unsigned, alias}, env, false, nil); err != nil {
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
