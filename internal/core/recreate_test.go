package core

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"orchard/internal/forge"
	"orchard/internal/gitx"
	"orchard/internal/store"
)

func releaseRepo(t *testing.T, atTag bool) (string, string) {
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
	commands := [][]string{{"init", "-q", "-b", "main"}, {"commit", "--allow-empty", "-qm", "original"}, {"tag", "-a", "v1.2.3", "-m", "Original message"}}
	if !atTag {
		commands = append(commands, []string{"commit", "--allow-empty", "-qm", "newer"})
	}
	for _, args := range commands {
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
	for _, scenario := range []string{"github", "gitlab", "stale", "detached", "unchanged", "remote-moved", "diverged", "missing", "local-only", "unconfirmed", "edited", "head-moved", "delete-refused", "create-refused"} {
		t.Run(scenario, func(t *testing.T) {
			stale := scenario == "stale" || scenario == "detached"
			origin, dir := releaseRepo(t, stale || scenario == "unchanged")
			git := func(path string, args ...string) {
				t.Helper()
				if out, err := exec.Command("git", append([]string{"-C", path}, args...)...).CombinedOutput(); err != nil {
					t.Fatalf("git %v: %s %v", args, out, err)
				}
			}
			if scenario == "detached" {
				git(dir, "checkout", "--detach", "v1.2.3")
			}
			if stale || scenario == "diverged" {
				git(origin, "commit", "--allow-empty", "-qm", "fix pushed from another machine")
			}
			if scenario == "diverged" {
				git(dir, "commit", "--allow-empty", "-qm", "different local changes")
			}
			if scenario == "local-only" {
				if out, err := exec.Command("git", "-C", origin, "tag", "-d", "v1.2.3").CombinedOutput(); err != nil {
					t.Fatalf("preparing local tag: %s %v", out, err)
				}
			}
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
			missing := scenario == "missing" || scenario == "local-only" || scenario == "unconfirmed"
			refuse := scenario == "create-refused"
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
				case http.MethodGet:
					switch {
					case missing:
						body = []byte("[]")
					case kind == forge.GitLab:
						body, _ = json.Marshal(fixture)
					default:
						body, _ = json.Marshal([]any{fixture})
					}
				case http.MethodDelete:
					events = append(events, "delete")
					id := "42"
					if kind == forge.GitLab {
						id = "v1.2.3"
					}
					if !strings.HasSuffix(r.URL.Path, "/releases/"+id) {
						t.Error("wrong ID deleted")
					}
					missing = true
					if scenario == "delete-refused" {
						status = 403
					}
				case http.MethodPost:
					events = append(events, "create")
					if err := json.NewDecoder(r.Body).Decode(&posted); err != nil {
						t.Fatal(err)
					}
					if refuse {
						status = 403
						break
					}
					if scenario == "unconfirmed" {
						status = 204
						break
					}
					if missing {
						fixture["name"], fixture["body"] = posted["name"], posted["body"]
					}
					missing = false
					if kind == forge.GitLab {
						fixture["commit"] = map[string]any{"id": posted["ref"]}
					}
					fixture["id"] = 84
					body, _ = json.Marshal(fixture)
				default:
					t.Errorf("unexpected method %s", r.Method)
				}
				return &http.Response{StatusCode: status, Status: strconv.Itoa(status), Body: io.NopCloser(strings.NewReader(string(body))), Request: r}, nil
			})
			ctx := t.Context()
			before, err := gitx.SnapshotTag(ctx, dir, origin, "v1.2.3")
			if err != nil {
				t.Fatal(err)
			}
			p, err := w.PrepareRecreation(ctx, dir, origin, "v1.2.3", acc, "me/app")
			if scenario == "unchanged" || scenario == "diverged" {
				if err == nil || len(events) != 0 {
					t.Fatalf("offered recreation without a newer unambiguous commit: %+v", p)
				}
				after, err := gitx.SnapshotTag(ctx, dir, origin, before.Name)
				if err != nil || before != after {
					t.Fatalf("changed the original tag: %+v %v", after, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			target, err := gitx.HeadCommit(ctx, origin)
			if stale && p.Source != "origin/main" {
				t.Fatalf("expected live branch, got %s", p.Source)
			}
			if err != nil || p.Target != target || p.Tag.Commit == target {
				t.Fatalf("incorrect target: %s, want %s: %v", p.Target, target, err)
			}
			if scenario == "remote-moved" {
				git(origin, "commit", "--allow-empty", "-qm", "another remote fix")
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
			case "edited", "head-moved", "remote-moved", "delete-refused":
				if after != p.Tag {
					t.Fatalf("tag changed: %+v", after)
				}
			default:
				if after.Commit != target || !after.Local || !after.Remote || after.Object == after.Commit || after.Object == p.Tag.Object {
					t.Fatalf("expected an annotated tag on %s, got %+v: %v", target, after, err)
				}
			}
			if stale {
				if local, err := gitx.HeadCommit(ctx, dir); err != nil || local != before.Commit {
					t.Fatalf("changed checkout: %s %v", local, err)
				}
			}
			copies, _ := filepath.Glob(filepath.Join(config, "release-recovery-*"))
			switch scenario {
			case "edited", "head-moved", "remote-moved":
				if err == nil || len(events) != 0 || len(copies) != 0 {
					t.Fatal("recreation continued after the confirmation became stale")
				}
				return
			case "missing", "local-only", "unconfirmed":
				if strings.Join(events, ",") != "create" || posted["tag_name"] != "v1.2.3" || posted["target_commitish"] != target || posted["name"] != "v1.2.3" || posted["body"] != "Original message\n" || posted["draft"] != false {
					t.Fatalf("missing release not published: %v %+v", events, posted)
				}
				if scenario == "unconfirmed" {
					if err == nil {
						t.Fatal("reported success with only a tag")
					}
				} else if err != nil || result.ID != "84" {
					t.Fatalf("release creation failed: %+v %v", result, err)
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
				if out, err := exec.Command("git", "-C", dir, "commit", "--allow-empty", "-qm", "fix again").CombinedOutput(); err != nil {
					t.Fatalf("moving HEAD: %s %v", out, err)
				}
				retry, err := w.PrepareRecreation(ctx, dir, origin, p.Tag.Name, acc, p.Slug)
				if err != nil || !retry.Recovered() || retry.Release.ID != "" || retry.Release.Notes != notes || retry.Release.Name != name {
					t.Fatalf("could not restore previous release: %+v %v", retry, err)
				}
				if _, err := w.Recreate(ctx, dir, retry); err == nil {
					t.Fatal("expected second failure")
				}
				refuse = false
				retry, err = w.PrepareRecreation(ctx, dir, origin, p.Tag.Name, acc, p.Slug)
				if err != nil || !retry.FinishRelease() || retry.Target == target {
					t.Fatalf("lost release details after another fix: %+v %v", retry, err)
				}
				posted = nil
				result, err = w.Recreate(ctx, dir, retry)
				if err != nil || result.ID != "84" || strings.Join(events, ",") != "delete,create,create,create" || posted["target_commitish"] != retry.Target || posted["name"] != name || posted["body"] != notes || posted["draft"] != true || posted["prerelease"] != true {
					t.Fatalf("retry failed: %+v %v %v", posted, err, events)
				}
				if remaining, _ := filepath.Glob(filepath.Join(config, "release-recovery-*")); len(remaining) != 0 {
					t.Fatal("recovery copy still present after successful retry")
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

func TestRecreateRequiresReleaseAccess(t *testing.T) {
	ctx := t.Context()
	origin, dir := releaseRepo(t, false)
	w, err := New(nil, store.OpenAt(filepath.Join(t.TempDir(), "state.json")), memVault{})
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	snap, err := gitx.SnapshotTag(ctx, dir, origin, "v1.2.3")
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = cliTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected write during failed lookup: %s", r.Method)
		}
		return nil, errors.New("release service unavailable")
	})
	for _, account := range []forge.Account{{}, {ID: "unsupported", Kind: forge.Bitbucket}, {ID: "missing", Kind: forge.GitHub}} {
		if _, err := w.PrepareRecreation(ctx, dir, origin, snap.Name, account, "me/app"); err == nil {
			t.Fatal("offered a tag-only recreation")
		}
		head, err := gitx.HeadCommit(ctx, dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Recreate(ctx, dir, Recreation{Target: head, Tag: snap, Origin: origin, Account: account, Slug: "me/app"}); err == nil {
			t.Fatal("allowed tag-only recreation")
		}
	}
	if after, err := gitx.SnapshotTag(ctx, dir, origin, snap.Name); err != nil || after != snap {
		t.Fatalf("mutated tag without release access: %+v %v", after, err)
	}
}
