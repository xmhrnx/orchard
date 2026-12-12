package signing

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"orchard/internal/coffer"
)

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
