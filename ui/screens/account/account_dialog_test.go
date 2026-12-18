package account

import (
	"testing"

	"orchard/internal/forge"
)

func TestConnectionMethods(t *testing.T) {
	d := NewAccountDialog(nil)
	d.Open()
	if !d.useCLI() || d.selected() != forge.GitHub || !d.showUsername() {
		t.Fatal("expected default GitHub CLI sign-in")
	}
	d.method.Choose(1)
	if d.useCLI() {
		t.Fatal("manual sign-in unavailable")
	}
	d.token.SetText("manual")
	d.kind.Choose(1)
	if d.selected() != forge.GitLab || !d.useCLI() || d.showUsername() || d.token.Text() != "" {
		t.Fatal("switching to GitLab did not reset the form")
	}
	d.method.Choose(1)
	if d.useCLI() || !d.showUsername() {
		t.Fatal("expected GitLab token form")
	}
	for _, host := range []string{"codeberg.org", "bitbucket.org"} {
		d.OpenFor(host)
		if d.supportsCLI() || d.useCLI() || !d.showUsername() {
			t.Errorf("unexpected sign-in method on %s", host)
		}
	}
	d.OpenFor("git.company.example")
	if !d.useCLI() || d.selected() != forge.GitLab || d.host.Text() != "git.company.example" {
		t.Error("missing self-hosted GitLab login")
	}
}
