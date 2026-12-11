package extension

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func script(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestValidName(t *testing.T) {
	for name, want := range map[string]bool{
		"a": true, "a1": true, "api-export": true,
		"": false, "-x": false, "A": false, "../x": false,
		"a/b": false, "a b": false, "x.exe": false,
	} {
		if got := ValidName(name); got != want {
			t.Errorf("ValidName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestDiscoverAndLookup(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	firstTag := script(t, first, "scan-tag", "")
	script(t, second, "scan-tag", "")
	script(t, second, "scan-zip", "")
	script(t, second, "scan-Bad", "")
	script(t, second, "other-ignored", "")
	exe := script(t, second, "scan-exe.exe", "")
	if err := os.WriteFile(filepath.Join(first, "scan-zip"), []byte("not executable"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(firstTag, filepath.Join(first, "scan-link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(first, "scan-directory"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := strings.Join([]string{"", "relative", first, second}, string(os.PathListSeparator))
	got, err := Discover("scan", path)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Extension{{"exe", exe}, {"link", filepath.Join(first, "scan-link")}, {"tag", firstTag}, {"zip", filepath.Join(second, "scan-zip")}}; !slices.Equal(got, want) {
		t.Fatalf("Discover() = %v, want %v", got, want)
	}
	if ext, err := Lookup("scan", path, "tag"); err != nil || ext.Path != firstTag {
		t.Errorf("Lookup(tag) = %v, %v", ext, err)
	}
	if ext, err := Lookup("scan", path, "zip"); err != nil || ext.Path != filepath.Join(second, "scan-zip") {
		t.Errorf("Lookup(zip) = %v, %v", ext, err)
	}
	if ext, err := Lookup("scan", path, "exe"); err != nil || ext.Path != exe {
		t.Errorf("Lookup(exe) = %v, %v", ext, err)
	}
	if _, err := Lookup("scan", path, "../tag"); !errors.Is(err, ErrNotFound) {
		t.Errorf("path traversal: %v", err)
	}
	if _, err := Discover("../scan", path); err == nil {
		t.Error("invalid host name was accepted")
	}
}

func TestEnvAndStandaloneBin(t *testing.T) {
	env, err := Env([]string{"HOME=/tmp/home", "SCAN_BIN=old", "OTHER=keep", "SCAN_BIN=again"}, "scan", "/bin/scan")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"HOME=/tmp/home", "OTHER=keep", "SCAN_BIN=/bin/scan"}; !slices.Equal(env, want) {
		t.Fatalf("Env() = %v, want %v", env, want)
	}
	if _, err := Env(nil, "scan", "relative"); err == nil {
		t.Fatal("accepted relative binary path")
	}
	t.Setenv("SCAN_TOOL_BIN", "")
	if bin, err := Bin("scan-tool"); err != nil || bin != "scan-tool" {
		t.Errorf("standalone Bin = %q, %v", bin, err)
	}
	t.Setenv("SCAN_TOOL_BIN", "/usr/bin/scan-tool")
	if bin, err := Bin("scan-tool"); err != nil || bin != "/usr/bin/scan-tool" {
		t.Errorf("dispatched Bin = %q, %v", bin, err)
	}
}
