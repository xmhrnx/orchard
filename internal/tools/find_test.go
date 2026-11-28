//go:build !windows

package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPathFromEnvTakesTheLastPathLine(t *testing.T) {
	out := "Welcome!\nPATH=/noise\nHOME=/h\nPATH=/a:/b\n"
	got := pathFromEnv(out)
	if strings.Join(got, ",") != "/a,/b" {
		t.Fatalf("got %v", got)
	}
	if pathFromEnv("no path here") != nil {
		t.Error("expected nil without a PATH line")
	}
}

// TestFindLooksInLocalBin reproduces macOS starting the app with a bare
// PATH while the giode installer put giode in ~/.local/bin.
func TestFindLooksInLocalBin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", "/usr/bin:/bin")
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	tool := filepath.Join(bin, "orchard-fake-tool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := Find("orchard-fake-tool")
	if err != nil || got != tool {
		t.Fatalf("Find = %q, %v; want %q", got, err, tool)
	}
	if !strings.Contains(SearchPath(), bin) {
		t.Error("~/.local/bin missing from the PATH given to commands")
	}
}

func TestFindSkipsFilesThatArentPrograms(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "orchard-not-exec"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Find("orchard-not-exec"); err == nil {
		t.Error("a non-executable file was found as a program")
	}
}

// TestAskLoginShellSeesProfilePath checks that a folder added only by
// the user's shell profile is found, as with Homebrew or nvm on a Mac.
func TestAskLoginShellSeesProfilePath(t *testing.T) {
	if _, err := os.Stat("/bin/bash"); err != nil {
		t.Skip("bash not installed")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("PATH", "/usr/bin:/bin")
	profile := "echo 'hello from the profile'\nexport PATH=\"/opt/from-profile/bin:$PATH\"\n"
	if err := os.WriteFile(filepath.Join(home, ".bash_profile"), []byte(profile), 0o644); err != nil {
		t.Fatal(err)
	}
	dirs := askLoginShell()
	if len(dirs) == 0 || dirs[0] != "/opt/from-profile/bin" {
		t.Fatalf("login shell PATH = %v", dirs)
	}
}
