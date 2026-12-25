package gitx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplaceTextTakesSecretsLiterally(t *testing.T) {
	if !HasFilterRepo() {
		t.Skip("git-filter-repo not installed")
	}
	dir := newRepo(t)
	ctx := context.Background()
	secrets := []string{"regex:h.nter2", "glob:pa*ss", "left==>right"}
	body := strings.Join(secrets, "\n") + "\nkeep hunter2\n"
	if err := os.WriteFile(filepath.Join(dir, "secret.env"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CreateCommit(ctx, dir, CommitOptions{Message: "add secrets", All: true}); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceText(ctx, dir, secrets); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "secret.env"))
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Repeat("***REMOVED***\n", 3) + "keep hunter2\n"; string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDiscoverReportsAMissingRoot(t *testing.T) {
	_, err := Discover(context.Background(), filepath.Join(t.TempDir(), "gone"), 3)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, want not exist", err)
	}
}

func TestIsAuthErrorSeesWrappedGitErrors(t *testing.T) {
	err := fmt.Errorf("fetching: %w", &Error{Args: []string{"fetch"}, Stderr: "remote: denied\nfatal: Authentication failed", Err: errors.New("exit status 128")})
	if !IsAuthError(err) {
		t.Fatal("a wrapped refusal was not recognised")
	}
}
