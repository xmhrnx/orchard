package overview

import (
	"github.com/xmhrnx/giode/v2"

	"orchard/internal/core"
	"orchard/ui/components"
)

func (s *Screen) body() giode.Element {
	all := s.env.WS.Repos()
	if len(all) == 0 {
		return s.plantYourFirstTree()
	}
	list := giode.Element(s.bodyBox())
	if len(s.rows) == 0 {
		list = repoListNothingMatches()
	}
	return s.bodyView(list)
}

func (s *Screen) item(i int) giode.Element {
	it := s.items[i]
	if it.section == nil {
		return s.itemBox(it)
	}
	sec := it.section
	ids := make([]string, len(sec.Repos))
	behind := 0
	for j, r := range sec.Repos {
		ids[j] = r.ID
		if r.Status.Behind > 0 {
			behind++
		}
	}
	key := sec.Key
	info := components.SectionInfo{Icon: sectionIcon(sec.Kind), Title: sec.Title, Count: len(sec.Repos), Behind: behind, Collapsed: s.collapsed[key]}
	return itemView(key, info, func() { s.collapsed[key] = !s.collapsed[key] }, func() { s.runOn(core.OpPull, ids) })
}

func sectionIcon(kind string) string {
	switch kind {
	case core.SectionHost:
		return "server"
	case core.SectionGroup:
		return "layers"
	case core.SectionLocal:
		return "folder"
	}
	return "link"
}
