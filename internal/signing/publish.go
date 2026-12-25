package signing

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func copyExclusive(src, dst string, mode os.FileMode) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, out.Close())
		if err != nil {
			_ = os.Remove(dst)
		}
	}()
	_, err = io.Copy(out, in)
	return err
}

func publish(ctx context.Context, x Executor, dir, artifacts string) error {
	parent := filepath.Join(dir, "dist", "signed")
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".staging-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	entries, err := os.ReadDir(artifacts)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		from, to := filepath.Join(artifacts, e.Name()), filepath.Join(stage, e.Name())
		if e.IsDir() {
			// ditto preserves macOS bundle symlinks and metadata.
			if err := x.Run("Staging signed app", "/usr/bin/ditto", []string{from, to}, nil, false, nil); err != nil {
				return err
			}
		} else {
			if err := copyExclusive(from, to, 0o644); err != nil {
				return err
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	out := filepath.Join(parent, time.Now().Format("20060102-150405")+"-"+strings.TrimPrefix(filepath.Base(stage), ".staging-"))
	if err := os.Rename(stage, out); err != nil {
		return err
	}
	x.Log("Signed artifacts: " + out)
	return nil
}
