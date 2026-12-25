package signing

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

func jdk(name string) string {
	if dir := os.Getenv("JAVA_HOME"); dir != "" && filepath.IsAbs(dir) {
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		return filepath.Join(dir, "bin", name)
	}
	return name
}

func apkSigner() (string, error) {
	home, _ := os.UserHomeDir()
	for _, root := range []string{
		os.Getenv("ANDROID_HOME"), os.Getenv("ANDROID_SDK_ROOT"),
		filepath.Join(home, "Library", "Android", "sdk"), filepath.Join(home, "Android", "Sdk"),
		filepath.Join(home, ".android", "sdk"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Android", "Sdk"),
	} {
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
	for s := range strings.SplitSeq(base, ".") {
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
