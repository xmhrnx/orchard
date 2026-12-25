package signing

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"orchard/internal/coffer"
)

type keystoreSource interface {
	Source
	PrepareKeystore(context.Context, coffer.Project) (coffer.KeystorePreparation, error)
	AddKeystorePassword(context.Context, coffer.Project, string) error
	StoreKeystore(context.Context, string, []byte) (string, error)
}

// CreateKeystore generates an Android upload key for project and stores it
// in the matched Coffer app.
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
	if importedAndroidKey(input.asset) && mapping(m, AndroidPassword) == "" {
		// A previous import may have finished before the second write.
		b, err := src.Fetch(ctx, selected, nil, []string{input.asset.ID})
		if err != nil {
			return err
		}
		defer b.Clear()
		key := b.Assets[input.asset.ID]
		if key.Kind != "file" || len(key.Data) == 0 || key.Password == "" {
			return errors.New("the imported Coffer keystore is incomplete")
		}
		x.Log("Reusing the existing Coffer keystore and completing its Giode secrets")
		return ensureGiodeSecrets(ctx, src, selected, key.Data, key.Password)
	}
	if input.name != "" || input.asset.ID != "" {
		return errors.New("Coffer already supplies a release keystore for this project; use that key instead")
	}
	if mapping(m, AndroidPassword) != "" {
		return errors.New("Coffer already has GIODE_KEYSTORE_PASS; resolve that conflict before creating a release key")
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
	args := []string{
		"-genkeypair", "-storetype", "PKCS12", "-keystore", staged,
		"-alias", "release", "-keyalg", "RSA", "-keysize", "2048", "-validity", "10950",
		"-storepass:env", keystoreEnv, "-keypass:env", keystoreEnv,
		"-dname", "CN=" + artifactName(c.App.Name),
	}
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
	_, storeErr := src.StoreKeystore(ctx, prepared.ImportID, data)
	if errors.Is(storeErr, coffer.ErrImportConflict) || errors.Is(storeErr, coffer.ErrImportExpired) || errors.Is(storeErr, coffer.ErrWriteDenied) || errors.Is(storeErr, coffer.ErrWriteUnsupported) {
		return storeErr
	}
	// A lost receipt can mean the import committed. Never generate another
	// key to recover. Only complete the password mapping after checking the file.
	if err := ensureGiodeSecrets(ctx, src, selected, data, pass); err != nil {
		return fmt.Errorf("could not confirm both Giode secrets in Coffer; retry Create keystore.release to complete an existing import: %w", errors.Join(storeErr, err))
	}
	x.Log("Verified ANDROID_KEYSTORE_BASE64 and GIODE_KEYSTORE_PASS in Coffer Secrets.")
	return nil
}
