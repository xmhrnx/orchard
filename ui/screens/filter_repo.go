package screens

import (
	"time"

	"orchard/internal/gitx"
)

// filterRepoEvery is how long a check for git-filter-repo is trusted.
// It is installed rarely, but may be while Orchard runs.
const filterRepoEvery = 10 * time.Second

// filterRepoCheck remembers whether git-filter-repo was found, so
// layouts don't search PATH every frame. Touch it on the UI goroutine
// only.
var filterRepoCheck struct {
	found bool
	at    time.Time
}

// hasFilterRepo reports whether git-filter-repo is installed, checking
// again at most every filterRepoEvery.
func hasFilterRepo() bool {
	if c := &filterRepoCheck; time.Since(c.at) >= filterRepoEvery {
		c.found, c.at = gitx.HasFilterRepo(), time.Now()
	}
	return filterRepoCheck.found
}
