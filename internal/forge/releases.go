package forge

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"time"
)

// Release is a published (or draft) release of a repository.
type Release struct {
	ID         string
	Tag        string
	Name       string
	Notes      string
	Author     string
	Target     string
	WebURL     string
	Draft      bool
	Prerelease bool
	Latest     bool
	Created    time.Time
	Published  time.Time
	Assets     []ReleaseAsset
}

// Downloads is how often the release's files were downloaded, summed.
func (r Release) Downloads() int {
	n := 0
	for _, a := range r.Assets {
		n += a.Downloads
	}
	return n
}

// ReleaseAsset is a file attached to a release.
type ReleaseAsset struct {
	Name      string
	URL       string
	Size      int64
	Downloads int
}

// NewRelease describes a release to create. When Tag doesn't exist yet,
// the service creates it at Target (a branch or commit).
type NewRelease struct {
	Tag           string
	Target        string
	Name          string
	Notes         string
	Draft         bool
	Prerelease    bool
	GenerateNotes bool
	ScheduledFor  time.Time
}

// ReleaseCaps says which release features a service has.
type ReleaseCaps struct {
	Drafts        bool
	Prereleases   bool
	GenerateNotes bool
}

// Releases is the release API of services that have one.
type Releases interface {
	// ReleaseCaps reports the release features of the service.
	ReleaseCaps() ReleaseCaps
	// Releases lists a repository's releases, newest first.
	Releases(ctx context.Context, repo string) ([]Release, error)
	// CreateRelease publishes or drafts a release. An empty ID means the
	// host accepted the request without returning a usable release object.
	CreateRelease(ctx context.Context, repo string, r NewRelease) (Release, error)
	// DeleteRelease removes a release; its tag stays.
	DeleteRelease(ctx context.Context, repo, id string) error
	// PublishRelease turns a draft into a published release.
	PublishRelease(ctx context.Context, repo, id string) error
}

// ErrNoReleases is returned for services without releases.
var ErrNoReleases = errors.New("this service has no releases")

// errNoDrafts is returned when publishing on a service without drafts.
var errNoDrafts = errors.New("this service has no draft releases")

// ReleasesOf returns the release API of a client, if its service has one.
func ReleasesOf(c Client) (Releases, bool) {
	r, ok := c.(Releases)
	return r, ok
}

// A successful POST can have an empty or unreadable response. Reload the
// list in that case instead of inviting the user to submit the release twice.
func creationResult(resp *http.Response, err error, r Release) (Release, error) {
	if resp != nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if err != nil || r.ID == "" || r.ID == "0" || r.Tag == "" {
			return Release{}, nil //nolint:nilerr // The release exists; only its description is unreadable.
		}
		return r, nil
	}
	return Release{}, err
}

// WithRelease inserts a creation response immediately, retaining the host's
// draft ordering and exactly one latest stable release.
func WithRelease(list []Release, created Release) []Release {
	out := make([]Release, 1, len(list)+1)
	out[0] = created
	for _, r := range list {
		if r.ID != created.ID {
			out = append(out, r)
		}
	}
	return sortReleases(out)
}

// sortReleases orders releases newest first and marks the latest: the
// newest one that is neither a draft nor a pre-release.
func sortReleases(list []Release) []Release {
	when := func(r Release) time.Time {
		if !r.Published.IsZero() {
			return r.Published
		}
		return r.Created
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Draft != list[j].Draft {
			return list[i].Draft
		}
		return when(list[i]).After(when(list[j]))
	})
	latest := false
	for i := range list {
		list[i].Latest = !latest && !list[i].Draft && !list[i].Prerelease
		latest = latest || list[i].Latest
	}
	return list
}

// ReleaseForTag includes drafts, which GitHub omits from the public
// by-tag endpoint. GitLab keys releases by tag, even beyond the first page.
func ReleaseForTag(ctx context.Context, rs Releases, repo, tag string) (Release, error) {
	if c, ok := rs.(*gitlabClient); ok {
		var rel gitlabRelease
		resp, err := c.http.get(ctx, c.project(repo)+"/releases/"+escapeID(tag), &rel)
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return Release{}, nil
		}
		if err != nil {
			return Release{}, err
		}
		if rel.TagName != tag {
			return Release{}, errors.New("unexpected release tag")
		}
		return rel.release(), nil
	}
	list, err := rs.Releases(ctx, repo)
	if err != nil {
		return Release{}, err
	}
	var result Release
	for _, r := range list {
		if r.Tag != tag {
			continue
		}
		if result.ID != "" {
			return Release{}, errors.New("multiple releases share this tag")
		}
		if r.ID == "" || r.ID == "0" {
			return Release{}, errors.New("release has no usable ID")
		}
		result = r
	}
	return result, nil
}
