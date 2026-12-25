package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	s := OpenAt(filepath.Join(t.TempDir(), "state.json"))
	st, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if st.Settings.Concurrency == 0 {
		t.Fatal("defaults not applied to a missing file")
	}
	st.Repos = append(st.Repos, Repo{ID: "1", Path: "/tmp/x", Name: "x"})
	if err := s.Save(st); err != nil {
		t.Fatal(err)
	}
	back, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Repos) != 1 || back.Repos[0].Name != "x" {
		t.Fatalf("round trip lost repos: %+v", back.Repos)
	}
}

func TestUpdateChecksDefaultAndOptOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s := OpenAt(path)
	for _, legacy := range []string{"", `{"settings":{"theme":"light"}}`} {
		if legacy != "" {
			if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		st, err := s.Load()
		if err != nil || !st.Settings.CheckForUpdates {
			t.Fatalf("default updates: %+v %v", st.Settings, err)
		}
		st.Settings.CheckForUpdates = false
		if err := s.Save(st); err != nil {
			t.Fatal(err)
		}
		back, err := s.Load()
		if err != nil || back.Settings.CheckForUpdates {
			t.Fatalf("saved opt-out: %+v %v", back.Settings, err)
		}
	}
}
