package signing

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func removeJarSignatures(src, dst string) (err error) {
	in, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	file, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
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
