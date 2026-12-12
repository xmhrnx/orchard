package signing

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"

	"orchard/internal/coffer"
)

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
