package env

import "testing"

func TestBackSkipsForgottenRepositories(t *testing.T) {
	var n Navigator
	n.OpenRepo("a")
	n.OpenRepo("b")
	n.Open(PageRepos)
	n.Forget("b")
	if n.Back(); n.Current().RepoID != "a" {
		t.Fatalf("went back to %+v", n.Current())
	}
}

func TestHistoryIsBounded(t *testing.T) {
	var n Navigator
	for range 3 * maxHistory {
		n.Open(PageSettings)
		n.Open(PageRepos)
	}
	if len(n.history) != maxHistory {
		t.Fatalf("remembers %d steps", len(n.history))
	}
}
