package signing

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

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
	if err := os.WriteFile(path, raw, 0o600); err != nil {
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
