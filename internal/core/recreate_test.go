package core

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"orchard/internal/forge"
	"orchard/internal/gitx"
	"orchard/internal/store"
)

func releaseRepo(t *testing.T) (string, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires git")
	}
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "author@example.org")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.org")
	origin := t.TempDir()
	dir := filepath.Join(t.TempDir(), "copy")
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "--allow-empty", "-qm", "original"}, {"tag", "-a", "v1.2.3", "-m", "Original message"}, {"commit", "--allow-empty", "-qm", "newer"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = origin
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("preparing repository: %s %v", out, err)
		}
	}
	if err := gitx.Clone(t.Context(), gitx.CloneOptions{URL: origin, Dest: dir}, nil); err != nil {
		t.Fatal(err)
	}
	return origin, dir
}

func TestRecreateRelease(t *testing.T) {
	for _, scenario := range []string{"github", "gitlab", "edited", "head-moved", "delete-refused", "create-refused"} {
		t.Run(scenario, func(t *testing.T) {
			origin, dir := releaseRepo(t)
			kind := forge.GitHub
			if scenario == "gitlab" {
				kind = forge.GitLab
			}
			acc := forge.Account{ID: "work", Host: forge.DefaultHost(kind), Kind: kind}
			config := t.TempDir()
			w, err := New(nil, store.OpenAt(filepath.Join(config, "state.json")), memVault{acc.TokenKey(): []byte("test")})
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			old := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = old })
			notes := "## Notes\n\nBuild 1\n"
			name := "App 1.2.3"
			var events []string
			var posted map[string]any
			fixture := map[string]any{"id": 42, "name": name, "tag_name": "v1.2.3", "body": notes, "description": notes, "prerelease": true, "draft": true, "target_commitish": "release", "upcoming_release": true, "released_at": "2030-12-31T00:00:00Z", "commit": map[string]string{"id": "original"}}
			http.DefaultTransport = cliTransport(func(r *http.Request) (*http.Response, error) {
				var body []byte
				status := 200
				if r.Header.Get("Authorization") != "Bearer test" {
					t.Error("missing login")
				}
				switch r.Method {
				case "GET":
					if kind == forge.GitLab {
						body, _ = json.Marshal(fixture)
					} else {
						body, _ = json.Marshal([]any{fixture})
					}
				case "DELETE":
					events = append(events, "delete")
					id := "42"
					if kind == forge.GitLab {
						id = "v1.2.3"
					}
					if !strings.HasSuffix(r.URL.Path, "/releases/"+id) {
						t.Error("wrong ID deleted")
					}
					if scenario == "delete-refused" {
						status = 403
					}
				case "POST":
					events = append(events, "create")
					if err := json.NewDecoder(r.Body).Decode(&posted); err != nil {
						t.Fatal(err)
					}
					if scenario == "create-refused" {
						status = 403
					}
					fixture["id"] = 84
					body, _ = json.Marshal(fixture)
				default:
					t.Errorf("unexpected method %s", r.Method)
				}
				return &http.Response{StatusCode: status, Status: fmt.Sprint(status), Body: io.NopCloser(strings.NewReader(string(body))), Request: r}, nil
			})
			ctx := t.Context()
			p, err := w.PrepareRecreation(ctx, dir, origin, "v1.2.3", acc, "me/app")
			if err != nil {
				t.Fatal(err)
			}
			target, err := gitx.HeadCommit(ctx, dir)
			if err != nil || p.Target != target || p.Tag.Commit == target {
				t.Fatalf("incorrect target: %s, want %s: %v", p.Target, target, err)
			}
			if scenario == "head-moved" {
				if out, err := exec.Command("git", "-C", dir, "commit", "--allow-empty", "-qm", "another fix").CombinedOutput(); err != nil {
					t.Fatalf("moving HEAD: %s %v", out, err)
				}
			}
			if scenario == "edited" {
				fixture["body"] = "Edited after confirmation"
			}
			result, err := w.Recreate(ctx, dir, p)
			after, checkErr := gitx.SnapshotTag(ctx, dir, origin, p.Tag.Name)
			if checkErr != nil {
				t.Fatal(checkErr)
			}
			switch scenario {
			case "edited", "head-moved", "delete-refused":
				if after != p.Tag {
					t.Fatalf("tag changed: %+v", after)
				}
			default:
				if after.Commit != target || !after.Local || !after.Remote || after.Object == after.Commit || after.Object == p.Tag.Object {
					t.Fatalf("expected an annotated tag on %s, got %+v: %v", target, after, err)
				}
			}
			copies, _ := filepath.Glob(filepath.Join(config, "release-recovery-*"))
			switch scenario {
			case "edited", "head-moved":
				if err == nil || len(events) != 0 || len(copies) != 0 {
					t.Fatal("recreation continued after the confirmation became stale")
				}
				return
			case "delete-refused":
				if err == nil || strings.Join(events, ",") != "delete" {
					t.Fatal("recreated after failed deletion")
				}
				return
			case "create-refused":
				if err == nil || len(copies) != 1 || !strings.Contains(err.Error(), copies[0]) {
					t.Fatal("no recovery copy after failed creation")
				}
				data, err := os.ReadFile(copies[0])
				var saved struct{ Release forge.NewRelease }
				if err != nil || json.Unmarshal(data, &saved) != nil || saved.Release.Target != target || saved.Release.Name != name || saved.Release.Notes != notes || saved.Release.Tag != "v1.2.3" {
					t.Fatal("lost original notes")
				}
				return
			}
			if err != nil || len(copies) != 0 || result.Tag != p.Tag.Name || strings.Join(events, ",") != "delete,create" {
				t.Fatalf("recreation failed: %v %v", err, events)
			}
			if posted["tag_name"] != p.Tag.Name || posted["name"] != name {
				t.Fatal("release identity changed")
			}
			if kind == forge.GitLab {
				if posted["description"] != notes || posted["released_at"] != fixture["released_at"] || posted["ref"] != target {
					t.Fatal("lost GitLab settings")
				}
			} else if posted["body"] != notes || posted["target_commitish"] != target || posted["draft"] != true || posted["prerelease"] != true || posted["generate_release_notes"] != false {
				t.Fatal("lost GitHub settings")
			}
		})
	}
}
