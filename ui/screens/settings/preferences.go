package settings

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/ui/env"
	"orchard/ui/theme"
)

func (s *Screen) sections() giode.Element {
	if theme.IsDark() {
		s.themeMode.SetSelected(0)
	} else {
		s.themeMode.SetSelected(1)
	}
	return s.sectionsView()
}

func (s *Screen) about() giode.Element {
	filterRepo := "not installed (optional, enables every rewrite tool)"
	if env.HasFilterRepo() {
		filterRepo = "installed"
	}
	version := giode.AppVersion
	if version == "" {
		version = "development build"
	}
	line := func(k, v string) giode.Element {
		return aboutRow(k, v)
	}
	return s.aboutView(line, version, filterRepo)
}
