package signing

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"

	"orchard/internal/coffer"
)

// Check the effective CI values, including any profile mappings, before
// reporting success. Neither a successful HTTP response nor a file asset
// alone means the Git hosting service will receive usable signing secrets.
func ensureGiodeSecrets(ctx context.Context, src keystoreSource, project coffer.Project, data []byte, pass string) error {
	m, err := src.Lookup(ctx, project)
	if err != nil {
		return err
	}
	if mapping(m, AndroidFile) == "" {
		return errors.New("Coffer is missing ANDROID_KEYSTORE_BASE64")
	}
	names := []string{AndroidFile}
	hasPassword := mapping(m, AndroidPassword) != ""
	if hasPassword {
		names = append(names, AndroidPassword)
	}
	b, err := src.Fetch(ctx, project, names, nil)
	if err != nil {
		return err
	}
	defer b.Clear()
	if b.Values[AndroidFile] != base64.StdEncoding.EncodeToString(data) {
		return errors.New("ANDROID_KEYSTORE_BASE64 does not match keystore.release; no secrets changed")
	}
	if hasPassword {
		if b.Values[AndroidPassword] != pass {
			return errors.New("GIODE_KEYSTORE_PASS does not match the keystore; existing secret preserved")
		}
		return nil
	}
	// Read back even on a failed receipt. Another request may already have
	// committed the identical password, and the endpoint never overwrites.
	writeErr := src.AddKeystorePassword(ctx, project, pass)
	result, err := src.Fetch(ctx, project, []string{AndroidPassword}, nil)
	if err != nil {
		return fmt.Errorf("checking GIODE_KEYSTORE_PASS: %w", errors.Join(writeErr, err))
	}
	defer result.Clear()
	if result.Values[AndroidPassword] != pass {
		return errors.New("GIODE_KEYSTORE_PASS does not match the keystore; existing secret preserved")
	}
	return nil
}
