package forge

import (
	"context"
	"sort"
	"time"
)

// Insights is what a hosting service knows about a repository beyond
// git: its standing, its traffic, who works on it and what it's made of.
// Parts a service doesn't offer, or that the account may not see, stay
// empty; Notes says why where it helps.
type Insights struct {
	Overview     Overview
	Languages    []Language
	Contributors []Contributor
	// Activity is commits per week, oldest first, for up to a year.
	Activity []WeekCount
	// ActivityPending is set while the service is still computing the
	// activity statistics; asking again shortly gets them.
	ActivityPending bool
	Traffic         *Traffic
	Community       *Community
	Pages           *PagesSite
	Downloads       Downloads
	// Notes explain missing parts, e.g. traffic needing push access.
	Notes []string
}

// Overview is a repository's headline numbers and facts.
type Overview struct {
	Description   string
	Homepage      string
	WebURL        string
	DefaultBranch string
	License       string
	Topics        []string
	Stars         int
	Forks         int
	Watchers      int
	OpenIssues    int
	OpenPulls     int
	// Commits is the total commit count where the service reports it.
	Commits int
	// SizeKB is the repository's size on the server.
	SizeKB   int64
	Private  bool
	Archived bool
	Fork     bool
	Created  time.Time
	Pushed   time.Time
	// Has* say which numbers the service reports, so zero can be told
	// from unknown.
	HasWatchers, HasPulls, HasCommits bool
}

// Language is one language's share of the code.
type Language struct {
	Name string
	// Share is the fraction of the code, 0 to 1.
	Share float64
}

// Contributor is someone who committed to the default branch.
type Contributor struct {
	Name    string
	Commits int
	WebURL  string
}

// WeekCount is a count for the week starting at Week.
type WeekCount struct {
	Week  time.Time
	Count int
	Days  []int // Sunday first, when supplied
}

// DayCount is a count and the number of distinct people behind it.
type DayCount struct {
	Day     time.Time
	Count   int
	Uniques int
}

// Traffic is who visited and cloned the repository recently (the last
// two weeks on GitHub, a month of fetches on GitLab).
type Traffic struct {
	Views        []DayCount
	ViewsTotal   int
	ViewsUnique  int
	Clones       []DayCount
	ClonesTotal  int
	ClonesUnique int
	// HasViews and HasUniques say which numbers the service reports.
	HasViews, HasUniques bool
	Referrers            []Referrer
	Paths                []PopularPath
}

// Referrer is a site that sent visitors.
type Referrer struct {
	Name    string
	Count   int
	Uniques int
}

// PopularPath is a page of the repository's site people visited.
type PopularPath struct {
	Path    string
	Title   string
	Count   int
	Uniques int
}

// Community is how complete the repository's project files are.
type Community struct {
	// Health is GitHub's community score, 0 to 100.
	Health int
	// Files lists the recommended files and whether each exists.
	Files []CommunityFile
}

// CommunityFile is one recommended project file.
type CommunityFile struct {
	Name    string
	Present bool
}

// Downloads sums release asset downloads.
type Downloads struct {
	Total int
	// Counted is set when the service counts downloads at all.
	Counted  bool
	Releases []ReleaseDownloads
	Files    []FileDownloads
}

// FileDownloads combines downloads of identically named assets across releases.
type FileDownloads struct {
	Name  string
	Total int
}

// ReleaseDownloads is one release's downloads.
type ReleaseDownloads struct {
	Tag   string
	Name  string
	Total int
}

// InsightsSource is implemented by services that report insights.
type InsightsSource interface {
	Insights(ctx context.Context, repo string) (Insights, error)
}

// InsightsOf returns a client's insights, if its service has them.
func InsightsOf(c Client) (InsightsSource, bool) {
	s, ok := c.(InsightsSource)
	return s, ok
}

// downloadsOf sums the asset downloads of releases, busiest first.
func downloadsOf(releases []Release, counted bool) Downloads {
	d := Downloads{Counted: counted}
	if !counted {
		return d
	}
	files := make(map[string]int)
	for _, r := range releases {
		for _, asset := range r.Assets {
			if asset.Name != "" && asset.Downloads > 0 {
				files[asset.Name] += asset.Downloads
			}
		}
		total := r.Downloads()
		d.Total += total
		name := r.Name
		if name == "" {
			name = r.Tag
		}
		d.Releases = append(d.Releases, ReleaseDownloads{Tag: r.Tag, Name: name, Total: total})
	}
	for name, total := range files {
		d.Files = append(d.Files, FileDownloads{Name: name, Total: total})
	}
	sort.Slice(d.Files, func(i, j int) bool {
		if d.Files[i].Total == d.Files[j].Total {
			return d.Files[i].Name < d.Files[j].Name
		}
		return d.Files[i].Total > d.Files[j].Total
	})
	sort.SliceStable(d.Releases, func(i, j int) bool { return d.Releases[i].Total > d.Releases[j].Total })
	return d
}

// sharesOf turns byte (or percent) counts per language into shares,
// largest first.
func sharesOf(counts map[string]float64) []Language {
	var sum float64
	for _, n := range counts {
		sum += n
	}
	if sum == 0 {
		return nil
	}
	out := make([]Language, 0, len(counts))
	for name, n := range counts {
		out = append(out, Language{Name: name, Share: n / sum})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Share != out[j].Share {
			return out[i].Share > out[j].Share
		}
		return out[i].Name < out[j].Name
	})
	return out
}
