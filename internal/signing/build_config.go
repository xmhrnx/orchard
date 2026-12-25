package signing

import (
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

type buildConfig struct {
	App struct {
		Name        string
		ID          string
		ShareTarget bool `toml:"share_target"`
	}
	MacOS struct {
		NotaryID string `toml:"notary_id"`
	}
}

func config(dir string) (buildConfig, error) {
	var c buildConfig
	_, err := toml.DecodeFile(filepath.Join(dir, "giode.toml"), &c)
	if err != nil {
		return c, errors.New("could not read giode.toml")
	}
	return c, nil
}

func targetExt(target string) string {
	switch target {
	case "android":
		return ".apk"
	case "aab":
		return ".aab"
	case "ios":
		return ".ipa"
	case "macos":
		return ".app"
	case "dmg":
		return ".dmg"
	}
	return ""
}

// Supported reports whether Orchard can sign builds for target.
func Supported(target string) bool { return targetExt(target) != "" }

func apple(target string) bool { return target == "ios" || target == "macos" || target == "dmg" }

var unsafeName = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func artifactName(name string) string {
	name = strings.Trim(unsafeName.ReplaceAllString(strings.TrimSpace(name), "-"), ".-")
	if len(name) > 80 {
		name = name[:80]
	}
	if name == "" {
		return "Orchard-build"
	}
	// Prefix Windows reserved file names, even when running on Unix and
	// building for a user who will share an artifact.
	base, _, _ := strings.Cut(strings.ToUpper(name), ".")
	if slices.Contains([]string{"CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9"}, base) {
		name = "app-" + name
	}
	return name
}
